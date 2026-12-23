package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/laragal/laragal/internal/updater"
)

var phpFolder = regexp.MustCompile(`^(?:php-|PHP\.PHP\.(?:NTS\.)?)(\d+\.\d+)`)

// phpEngines maps each installed PHP version to its FastCGI binary (bin first, then WinGet)
func phpEngines() map[string]string {
	roots := []string{"bin"}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		roots = append(roots, filepath.Join(local, "Microsoft", "WinGet", "Packages"))
	}
	engines := map[string]string{}
	for _, root := range roots {
		entries, _ := os.ReadDir(root)
		for _, e := range entries {
			m := phpFolder.FindStringSubmatch(e.Name())
			if m == nil || engines[m[1]] != "" {
				continue
			}
			exe := filepath.Join(root, e.Name(), "php-cgi.exe")
			if _, err := os.Stat(exe); err == nil {
				engines[m[1]] = exe
			}
		}
	}
	return engines
}

// InstalledPHPVersions lists the versions that can actually run, newest first
func (a *App) InstalledPHPVersions() []string {
	versions := []string{}
	for v := range phpEngines() {
		versions = append(versions, v)
	}
	slices.SortFunc(versions, func(x, y string) int {
		if updater.IsVersionNewer(x, y) {
			return 1
		}
		return -1
	})
	return versions
}

// resolvePHP returns the version that will really serve a project configured for requested:
// itself, else the nearest newer installed one, else the newest
func (a *App) resolvePHP(requested string) string {
	versions := a.InstalledPHPVersions()
	// no managed install at all: PHP comes from PATH, keep the configured label
	if len(versions) == 0 || slices.Contains(versions, strings.TrimSpace(requested)) {
		return requested
	}
	for i := len(versions) - 1; i >= 0; i-- {
		if updater.IsVersionNewer(requested, versions[i]) {
			return versions[i]
		}
	}
	return versions[0]
}
