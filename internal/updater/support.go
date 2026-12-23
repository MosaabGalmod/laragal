package updater

import (
	"context"
	"encoding/json"
	"regexp"
	"time"
)

const (
	phpStatesURL   = "https://www.php.net/releases/states.php?json"
	mariaMajorsURL = "https://downloads.mariadb.org/rest-api/mariadb/"
	endingSoonDays = 90
)

// Offline fallback only: the live feeds override these on every check
var pinnedPHPSupport = map[string]string{
	"7.4": "2022-11-28",
	"8.0": "2023-11-26",
	"8.1": "2025-12-31",
	"8.2": "2026-12-31",
	"8.3": "2027-12-31",
	"8.4": "2028-12-31",
	"8.5": "2029-12-31",
	"8.6": "2030-12-31",
}

// supportDates returns the last supported day per runtime name, from the official sites
func supportDates(ctx context.Context, fetch func(context.Context, string) ([]byte, error), mariaSeries string) map[string]string {
	dates := map[string]string{}
	for branch, date := range pinnedPHPSupport {
		dates["php-"+branch] = date
	}

	if data, err := fetch(ctx, phpStatesURL); err == nil {
		var majors map[string]map[string]struct {
			End string `json:"security_support_end"`
		}
		if json.Unmarshal(data, &majors) == nil {
			for _, branches := range majors {
				for branch, info := range branches {
					if len(info.End) >= 10 {
						dates["php-"+branch] = info.End[:10]
					}
				}
			}
		}
	}

	if data, err := fetch(ctx, mariaMajorsURL); err == nil {
		var feed struct {
			Releases []struct {
				ID  string `json:"release_id"`
				End string `json:"release_eol_date"`
			} `json:"major_releases"`
		}
		if json.Unmarshal(data, &feed) == nil {
			for _, r := range feed.Releases {
				if r.ID == mariaSeries {
					dates["mysql"] = r.End
				}
			}
		}
	}
	return dates
}

// supportState returns "ended", "ending" or "" for a last supported day (YYYY-MM-DD)
func supportState(date string, now time.Time) string {
	last, err := time.Parse("2006-01-02", date)
	if err != nil {
		return ""
	}
	switch end := last.AddDate(0, 0, 1); {
	case !now.Before(end):
		return "ended"
	case now.AddDate(0, 0, endingSoonDays).After(end):
		return "ending"
	}
	return ""
}

var removableRuntime = regexp.MustCompile(`^(php-\d+\.\d+|redis|mailpit)$`)

// IsRemovable reports whether a runtime may be deleted: the web server and database may not
func IsRemovable(name string) bool {
	return removableRuntime.MatchString(name)
}
