package updater

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestSupportState(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	for date, want := range map[string]string{
		"2025-12-31": "ended", "2026-12-31": "ending", "2027-12-31": "", "": "", "soon": "",
	} {
		if got := supportState(date, now); got != want {
			t.Errorf("%q: got %q want %q", date, got, want)
		}
	}
	// the last day of support is still supported
	if got := supportState("2026-12-31", time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC)); got != "ending" {
		t.Errorf("31 Dec: got %q", got)
	}
}

func TestSupportDatesFollowOfficialFeeds(t *testing.T) {
	get := func(offline bool) map[string]RuntimeUpdateInfo {
		updates := CheckUpdates(context.Background(), CheckOptions{
			InstalledVersions: map[string]string{"php-8.3": "8.3.38", "mysql": "10.11.10"},
			Fetch: func(_ context.Context, url string) ([]byte, error) {
				switch {
				case offline:
				case strings.Contains(url, "states.php"):
					// deliberately differs from the pinned fallback
					return []byte(`{"8":{"8.3":{"security_support_end":"2020-05-01T00:00:00+00:00"}}}`), nil
				case strings.HasSuffix(url, "/rest-api/mariadb/"):
					return []byte(`{"major_releases":[{"release_id":"10.11","release_eol_date":"2021-02-16"},{"release_id":"13.1","release_eol_date":null}]}`), nil
				}
				return nil, errors.New("offline")
			},
		})
		byName := map[string]RuntimeUpdateInfo{}
		for _, u := range updates {
			byName[u.Name] = u
		}
		return byName
	}

	live := get(false)
	for name, date := range map[string]string{"php-8.3": "2020-05-01", "mysql": "2021-02-16"} {
		if u := live[name]; u.SupportEnd != date || u.Support != "ended" {
			t.Errorf("%s: got %q %q", name, u.SupportEnd, u.Support)
		}
	}
	if got := get(true)["php-8.3"].SupportEnd; got != "2027-12-31" {
		t.Errorf("offline must fall back to the pinned date, got %q", got)
	}
}
