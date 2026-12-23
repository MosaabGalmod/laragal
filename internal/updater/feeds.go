package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	phpFeedURL     = "https://downloads.php.net/~windows/releases/releases.json"
	phpDownloadURL = "https://downloads.php.net/~windows/releases/"
	phpTagsURL     = "https://www.php.net/releases/index.php?json&max=100&version="
	caddyFeedURL   = "https://api.github.com/repos/caddyserver/caddy/releases/latest"
	mailpitFeedURL = "https://api.github.com/repos/axllent/mailpit/releases/latest"
	mariaFeedURL   = "https://downloads.mariadb.org/rest-api/mariadb/%s/"
	mariaZipURL    = "https://archive.mariadb.org/mariadb-%[1]s/winx64-packages/mariadb-%[1]s-winx64.zip"
)

// release is the newest downloadable build reported by an official feed
type release struct {
	Version string
	URL     string
	SHA256  string
}

func httpFetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "LaraGal-Updater/1.0")
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %s", url, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 20<<20))
}

// ParsePHPReleasesJSON parses the windows.php.net releases.json feed, keyed by minor branch
func ParsePHPReleasesJSON(data []byte) (map[string]release, error) {
	var raw map[string]map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	result := make(map[string]release)
	for minor, entries := range raw {
		var rel release
		_ = json.Unmarshal(entries["version"], &rel.Version)
		for key, value := range entries {
			// e.g. "nts-vs17-x64"
			if !strings.HasPrefix(key, "nts-") || !strings.HasSuffix(key, "-x64") {
				continue
			}
			var build struct {
				Zip struct{ Path, SHA256 string }
			}
			if json.Unmarshal(value, &build) == nil && build.Zip.Path != "" {
				rel.URL = phpDownloadURL + build.Zip.Path
				rel.SHA256 = build.Zip.SHA256
			}
		}
		if rel.Version != "" && rel.URL != "" {
			result[minor] = rel
		}
	}
	return result, nil
}

// hasSecurityRelease reports whether any release in (current, latest] is tagged as a security fix
func hasSecurityRelease(data []byte, current, latest string) bool {
	var releases map[string]struct {
		Tags []string `json:"tags"`
	}
	if json.Unmarshal(data, &releases) != nil {
		return false
	}
	for version, rel := range releases {
		if !IsVersionNewer(current, version) || IsVersionNewer(latest, version) {
			continue
		}
		for _, tag := range rel.Tags {
			if tag == "security" {
				return true
			}
		}
	}
	return false
}

func parseGitHubRelease(data []byte, assetSuffix string) (release, bool) {
	var feed struct {
		TagName string `json:"tag_name"`
		Assets  []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if json.Unmarshal(data, &feed) != nil {
		return release{}, false
	}
	for _, asset := range feed.Assets {
		if strings.HasSuffix(asset.Name, assetSuffix) {
			return release{CleanVersionString(feed.TagName), asset.URL, strings.TrimPrefix(asset.Digest, "sha256:")}, true
		}
	}
	return release{}, false
}

// parseMariaDBReleases returns the newest patch release listed for one MariaDB series
func parseMariaDBReleases(data []byte) (release, bool) {
	var feed struct {
		Releases map[string]struct {
			Files []struct {
				Name     string `json:"file_name"`
				Checksum struct {
					SHA256 string `json:"sha256sum"`
				} `json:"checksum"`
			} `json:"files"`
		} `json:"releases"`
	}
	if json.Unmarshal(data, &feed) != nil {
		return release{}, false
	}
	latest := ""
	for version := range feed.Releases {
		if latest == "" || IsVersionNewer(latest, version) {
			latest = version
		}
	}
	if latest == "" {
		return release{}, false
	}
	rel := release{Version: latest, URL: fmt.Sprintf(mariaZipURL, latest)}
	for _, f := range feed.Releases[latest].Files {
		if f.Name == "mariadb-"+latest+"-winx64.zip" {
			rel.SHA256 = f.Checksum.SHA256
		}
	}
	return rel, true
}
