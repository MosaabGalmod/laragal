package updater_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/laragal/laragal/internal/updater"
)

// Shape of the live windows.php.net feed: "version" is a sibling of the build entries.
const phpFeed = `{"8.4":{"version":"8.4.29","source":{"path":"php-8.4.29-src.zip"},
	"nts-vs17-x64":{"zip":{"path":"php-8.4.29-nts-Win32-vs17-x64.zip","sha256":"abc"}},
	"ts-vs17-x64":{"zip":{"path":"php-8.4.29-Win32-vs17-x64.zip","sha256":"def"}}},
	"8.6":{"version":"8.6.1","nts-vs18-x64":{"zip":{"path":"php-8.6.1-nts-Win32-vs18-x64.zip"}}},
	"7.4":{"version":"7.4.33"}}`

func fakeFetch(_ context.Context, url string) ([]byte, error) {
	for key, body := range map[string]string{
		"releases.json": phpFeed,
		"version=8.4":   `{"8.4.29":{"tags":[]},"8.4.20":{"tags":["security"]},"8.4.1":{"tags":["security"]}}`,
		"caddy":         `{"tag_name":"v2.11.9","assets":[{"name":"caddy_2.11.9_windows_amd64.zip","browser_download_url":"https://example/caddy.zip","digest":"sha256:c1"}]}`,
		"mailpit":       `{"tag_name":"v1.35.1","assets":[{"name":"mailpit-windows-amd64.zip","browser_download_url":"https://example/mailpit.zip"}]}`,
		"mariadb":       `{"releases":{"10.11.9":{},"10.11.20":{"files":[{"file_name":"mariadb-10.11.20-winx64.zip","checksum":{"sha256sum":"m1"}}]}}}`,
	} {
		if strings.Contains(url, key) {
			return []byte(body), nil
		}
	}
	return nil, errors.New("offline")
}

func TestCheckUpdates_LiveFeeds(t *testing.T) {
	updates := updater.CheckUpdates(context.Background(), updater.CheckOptions{
		Fetch: fakeFetch,
		InstalledVersions: map[string]string{
			"php-8.4": "8.4.10", "caddy": "2.8.4", "mailpit": "1.21.8", "mysql": "10.11.10",
		},
	})
	got := map[string]updater.RuntimeUpdateInfo{}
	for _, u := range updates {
		got[u.Name] = u
	}

	for name, want := range map[string]struct{ version, url, sha string }{
		"php-8.4": {"8.4.29", "https://downloads.php.net/~windows/releases/php-8.4.29-nts-Win32-vs17-x64.zip", "abc"},
		"caddy":   {"2.11.9", "https://example/caddy.zip", "c1"},
		"mailpit": {"1.35.1", "https://example/mailpit.zip", ""},
		"mysql":   {"10.11.20", "https://archive.mariadb.org/mariadb-10.11.20/winx64-packages/mariadb-10.11.20-winx64.zip", "m1"},
	} {
		u := got[name]
		if u.LatestVersion != want.version || u.DownloadURL != want.url || u.SHA256 != want.sha || !u.HasUpdate {
			t.Errorf("%s: got %+v", name, u)
		}
	}
	// 8.4.20 (between installed and latest) was a security release
	if !got["php-8.4"].IsSecurityFix {
		t.Errorf("php-8.4 must be flagged as a security update")
	}
	if got["php-8.6"].LatestVersion != "8.6.1" {
		t.Errorf("new PHP branch from the feed must be listed, got %+v", got["php-8.6"])
	}
	if _, ok := got["php-7.4"]; ok {
		t.Errorf("end-of-life branches must not be listed")
	}
}

func TestCheckUpdates_GracefulOfflineFallback(t *testing.T) {
	// Point to unreachable port with immediate timeout
	opts := updater.CheckOptions{
		Fetch: func(context.Context, string) ([]byte, error) { return nil, errors.New("offline") },
		InstalledVersions: map[string]string{
			"php-8.3": "8.3.16",
		},
	}

	updates := updater.CheckUpdates(context.Background(), opts)
	if len(updates) == 0 {
		t.Errorf("expected graceful fallback updates list even when offline")
	}
}
