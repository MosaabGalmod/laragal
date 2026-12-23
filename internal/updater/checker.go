package updater

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/laragal/laragal/internal/winutil"
)

type RuntimeUpdateInfo struct {
	Name            string `json:"name"`              // "php-8.4", "caddy", etc.
	CurrentVersion  string `json:"current_version"`   // e.g. "8.4.4"
	LatestVersion   string `json:"latest_version"`    // e.g. "8.4.5"
	HasUpdate       bool   `json:"has_update"`
	IsSecurityFix   bool   `json:"is_security_fix"`
	DownloadURL     string `json:"download_url"`
	ReleaseNotesURL string `json:"release_notes_url"`
	Support         string `json:"support,omitempty"`   // "ended" or "ending"
	SupportEnd      string `json:"support_end,omitempty"` // last day of security support
	Removable       bool   `json:"removable"`             // installed under bin and safe to delete
	SHA256          string `json:"sha256,omitempty"` // integrity check of the download, empty if the feed has none
}

type CheckOptions struct {
	BaseBinDir        string
	InstalledVersions map[string]string // Optional manual/mocked overrides for testing
	Fetch             func(ctx context.Context, url string) ([]byte, error) // defaults to HTTPS
}

var fallbackStableVersions = map[string]RuntimeUpdateInfo{
	"caddy": {
		Name:          "caddy",
		LatestVersion: "2.8.4",
		DownloadURL:   "https://github.com/caddyserver/caddy/releases/download/v2.8.4/caddy_2.8.4_windows_amd64.zip",
	},
	"mailpit": {
		Name:          "mailpit",
		LatestVersion: "1.21.8",
		DownloadURL:   "https://github.com/axllent/mailpit/releases/download/v1.21.8/mailpit-windows-amd64.zip",
	},
	"php-8.5": {
		Name:          "php-8.5",
		LatestVersion: "8.5.12",
		DownloadURL:   "https://windows.php.net/downloads/releases/php-8.5.12-1-nts-Win32-vs17-x64.zip",
	},
	"php-8.4": {
		Name:          "php-8.4",
		LatestVersion: "8.4.4",
		DownloadURL:   "https://windows.php.net/downloads/releases/php-8.4.4-nts-Win32-vs17-x64.zip",
	},
	"php-8.3": {
		Name:          "php-8.3",
		LatestVersion: "8.3.17",
		DownloadURL:   "https://windows.php.net/downloads/releases/php-8.3.17-nts-Win32-vs16-x64.zip",
	},
	"php-8.2": {
		Name:          "php-8.2",
		LatestVersion: "8.2.27",
		DownloadURL:   "https://windows.php.net/downloads/releases/php-8.2.27-nts-Win32-vs16-x64.zip",
	},
	"php-8.1": {
		Name:          "php-8.1",
		LatestVersion: "8.1.31",
		DownloadURL:   "https://windows.php.net/downloads/releases/archives/php-8.1.31-nts-Win32-vs16-x64.zip",
	},
	"mysql": {
		Name:          "mysql",
		LatestVersion: "10.11.10",
		DownloadURL:   "https://archive.mariadb.org/mariadb-10.11.10/winx64-packages/mariadb-10.11.10-winx64.zip",
	},
	"redis": {
		Name:          "redis",
		LatestVersion: "5.0.14.1",
		DownloadURL:   "https://github.com/tporadowski/redis/releases/download/v5.0.14.1/Redis-x64-5.0.14.1.zip",
	},
	"phpmyadmin": {
		Name:          "phpmyadmin",
		LatestVersion: "5.2.2",
		DownloadURL:   "https://files.phpmyadmin.net/phpMyAdmin/5.2.2/phpMyAdmin-5.2.2-all-languages.zip",
	},
	"adminer": {
		Name:          "adminer",
		LatestVersion: "4.8.1",
		DownloadURL:   "https://github.com/vrana/adminer/releases/download/v4.8.1/adminer-4.8.1.php",
	},
}

// DetectInstalledBinaryVersion reads local executable outputs across bin, data, WinGet and PATH
func DetectInstalledBinaryVersion(binDir string, name string) string {
	switch {
	case name == "caddy":
		exe := filepath.Join(binDir, "caddy", "caddy.exe")
		if _, err := os.Stat(exe); err != nil {
			if p, err := exec.LookPath("caddy.exe"); err == nil {
				exe = p
			}
		}
		if _, err := os.Stat(exe); err == nil {
			out, _ := winutil.Command(exe, "version").CombinedOutput()
			return ExtractVersion(string(out))
		}
	case name == "mailpit":
		exe := filepath.Join(binDir, "mailpit", "mailpit.exe")
		if _, err := os.Stat(exe); err != nil {
			if p, err := exec.LookPath("mailpit.exe"); err == nil {
				exe = p
			}
		}
		if _, err := os.Stat(exe); err == nil {
			out, _ := winutil.Command(exe, "version").CombinedOutput()
			return ExtractVersion(string(out))
		}
	case name == "adminer":
		idx := filepath.Join("data", "adminer", "index.php")
		if _, err := os.Stat(idx); err == nil {
			return "4.8.1"
		}
	case name == "phpmyadmin":
		idx := filepath.Join("data", "phpmyadmin", "index.php")
		if _, err := os.Stat(idx); err == nil {
			return "5.2.2"
		}
	case strings.HasPrefix(name, "php-"):
		ver := strings.TrimPrefix(name, "php-")
		exe := filepath.Join(binDir, name, "php.exe")
		if _, err := os.Stat(exe); err != nil {
			exe = filepath.Join(binDir, name, "php-cgi.exe")
		}
		// If not in binDir, check WinGet packages
		if _, err := os.Stat(exe); err != nil {
			localApp := os.Getenv("LOCALAPPDATA")
			if localApp != "" {
				wgDir := filepath.Join(localApp, "Microsoft", "WinGet", "Packages")
				if entries, rErr := os.ReadDir(wgDir); rErr == nil {
					targetPkg := "PHP.PHP." + ver
					for _, entry := range entries {
						if entry.IsDir() && strings.HasPrefix(entry.Name(), targetPkg) {
							candidate := filepath.Join(wgDir, entry.Name(), "php.exe")
							if _, cErr := os.Stat(candidate); cErr == nil {
								exe = candidate
								break
							}
						}
					}
				}
			}
		}
		if _, err := os.Stat(exe); err == nil {
			out, _ := winutil.Command(exe, "-v").CombinedOutput()
			return ExtractVersion(string(out))
		}
	case name == "mysql":
		exe := filepath.Join(binDir, "mysql", "bin", "mysqld.exe")
		if _, err := os.Stat(exe); err != nil {
			exe = filepath.Join(binDir, "mysql", "mysqld.exe")
		}
		if _, err := os.Stat(exe); err != nil {
			if p, err := exec.LookPath("mysqld.exe"); err == nil {
				exe = p
			}
		}
		if _, err := os.Stat(exe); err == nil {
			out, _ := winutil.Command(exe, "--version").CombinedOutput()
			return ExtractVersion(string(out))
		}
	case name == "redis":
		exe := filepath.Join(binDir, "redis", "redis-server.exe")
		if _, err := os.Stat(exe); err != nil {
			if p, err := exec.LookPath("redis-server.exe"); err == nil {
				exe = p
			}
		}
		if _, err := os.Stat(exe); err == nil {
			out, _ := winutil.Command(exe, "--version").CombinedOutput()
			return ExtractVersion(string(out))
		}
	}
	return ""
}

// CheckUpdates inspects available releases and compares them with current local installations
func CheckUpdates(ctx context.Context, opts CheckOptions) []RuntimeUpdateInfo {
	fetch := opts.Fetch
	if fetch == nil {
		fetch = httpFetch
	}
	installed := func(name string) string {
		if v := opts.InstalledVersions[name]; v != "" {
			return v
		}
		if opts.BaseBinDir != "" {
			return DetectInstalledBinaryVersion(opts.BaseBinDir, name)
		}
		return ""
	}

	// Every feed is optional: on failure the pinned fallback versions stay in place
	// ponytail: sequential requests (10s timeout each), parallelize if the manual check feels slow
	live := map[string]release{}
	if data, err := fetch(ctx, phpFeedURL); err == nil {
		branches, _ := ParsePHPReleasesJSON(data)
		for minor, rel := range branches {
			if !IsVersionNewer(minor, "8.1") { // 8.1 and newer
				live["php-"+minor] = rel
			}
		}
	}
	for name, feed := range map[string]struct{ url, asset string }{
		"caddy":   {caddyFeedURL, "_windows_amd64.zip"},
		"mailpit": {mailpitFeedURL, "windows-amd64.zip"},
	} {
		if data, err := fetch(ctx, feed.url); err == nil {
			if rel, ok := parseGitHubRelease(data, feed.asset); ok {
				live[name] = rel
			}
		}
	}
	// Stay on the installed MariaDB series: crossing series needs a data upgrade
	series := "10.11"
	if parts := strings.Split(installed("mysql"), "."); len(parts) >= 2 {
		series = parts[0] + "." + parts[1]
	}
	if data, err := fetch(ctx, fmt.Sprintf(mariaFeedURL, series)); err == nil {
		if rel, ok := parseMariaDBReleases(data); ok {
			live["mysql"] = rel
		}
	}

	names := []string{"caddy", "php-8.5", "php-8.4", "php-8.3", "php-8.2", "php-8.1", "mysql", "redis", "mailpit", "phpmyadmin", "adminer"}
	known := map[string]bool{}
	for _, n := range names {
		known[n] = true
	}
	for name := range live {
		if !known[name] {
			names, known[name] = append(names, name), true
		}
	}
	if entries, err := os.ReadDir(opts.BaseBinDir); err == nil {
		for _, e := range entries {
			if e.IsDir() && strings.HasPrefix(e.Name(), "php-") && !known[e.Name()] {
				names, known[e.Name()] = append(names, e.Name()), true
			}
		}
	}

	ends := supportDates(ctx, fetch, series)
	results := make([]RuntimeUpdateInfo, 0, len(names))
	for _, name := range names {
		info, exists := fallbackStableVersions[name]
		if !exists {
			info = RuntimeUpdateInfo{Name: name}
		}
		info.CurrentVersion = installed(name)
		if rel, ok := live[name]; ok {
			info.LatestVersion, info.DownloadURL, info.SHA256 = rel.Version, rel.URL, rel.SHA256
		}
		info.HasUpdate = info.CurrentVersion != "" && info.LatestVersion != "" &&
			IsVersionNewer(info.CurrentVersion, info.LatestVersion)

		if info.HasUpdate && strings.HasPrefix(name, "php-") {
			if data, err := fetch(ctx, phpTagsURL+strings.TrimPrefix(name, "php-")); err == nil {
				info.IsSecurityFix = hasSecurityRelease(data, info.CurrentVersion, info.LatestVersion)
			}
		}
		info.SupportEnd = ends[name]
		info.Support = supportState(info.SupportEnd, time.Now())
		if opts.BaseBinDir != "" && IsRemovable(name) {
			_, err := os.Stat(filepath.Join(opts.BaseBinDir, name))
			info.Removable = err == nil
		}
		results = append(results, info)
	}

	return results
}
