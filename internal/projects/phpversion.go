package projects

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// PHPPortForVersion returns the FastCGI port for a given PHP version string.
// Dynamic formula: 9000 + (major * 10) + minor (e.g. 8.1 -> 9081, 8.4 -> 9084, 8.5 -> 9085, 9.0 -> 9090).
func PHPPortForVersion(version string) int {
	norm := NormalizePHPVersion(version)
	parts := strings.Split(norm, ".")
	if len(parts) == 2 {
		major, err1 := strconv.Atoi(parts[0])
		minor, err2 := strconv.Atoi(parts[1])
		if err1 == nil && err2 == nil && major >= 7 && major <= 15 {
			port := 9000 + (major * 10) + minor
			if port >= 9000 && port <= 9999 {
				return port
			}
		}
	}
	return 9083
}

// NormalizePHPVersion returns a standard string like "8.3", "8.4", "8.5", "9.0", etc.
func NormalizePHPVersion(version string) string {
	v := strings.TrimSpace(strings.ToLower(version))
	v = strings.TrimPrefix(v, "php")
	v = strings.TrimPrefix(v, "-")
	v = strings.TrimSpace(v)

	// Check if it is in the form 85 or 84 -> 8.5, 8.4
	if len(v) == 2 && v[0] >= "7"[0] && v[0] <= "9"[0] && v[1] >= "0"[0] && v[1] <= "9"[0] {
		return fmt.Sprintf("%c.%c", v[0], v[1])
	}

	match := phpVersionRegex.FindStringSubmatch(v)
	if len(match) == 3 {
		return match[1] + "." + match[2]
	}

	if v != "" {
		return v
	}
	return "8.3"
}

type composerFile struct {
	Require map[string]string `json:"require"`
}

// DetectComposerPHPVersion parses composer.json and extracts the required PHP version
func DetectComposerPHPVersion(composerPath string) string {
	data, err := os.ReadFile(composerPath)
	if err != nil {
		return ""
	}
	var comp composerFile
	if err := json.Unmarshal(data, &comp); err != nil {
		return ""
	}
	phpReq, ok := comp.Require["php"]
	if !ok || phpReq == "" {
		return ""
	}
	return ParsePHPConstraint(phpReq)
}

// ParsePHPConstraint maps a composer PHP constraint like "^8.5", "^8.4", "~8.2.0", "8.1.*" to a normalized version string.
func ParsePHPConstraint(constraint string) string {
	c := strings.ToLower(strings.TrimSpace(constraint))
	if c == "" {
		return ""
	}

	// Find all X.Y version mentions and select the highest version found
	matches := phpVersionRegex.FindAllStringSubmatch(c, -1)
	var bestVer string
	var bestMajor, bestMinor int

	for _, m := range matches {
		if len(m) == 3 {
			major, _ := strconv.Atoi(m[1])
			minor, _ := strconv.Atoi(m[2])
			if major > bestMajor || (major == bestMajor && minor > bestMinor) {
				bestMajor = major
				bestMinor = minor
				bestVer = fmt.Sprintf("%d.%d", major, minor)
			}
		}
	}

	if bestVer != "" {
		if bestMajor < 8 || (bestMajor == 8 && bestMinor == 0) {
			return "8.1"
		}
		return bestVer
	}

	// Legacy constraints fallback
	if strings.Contains(c, "8.0") || strings.Contains(c, "7.4") || strings.Contains(c, "7.3") {
		return "8.1"
	}

	return ""
}

// DetectPlatformCheckPHPVersion inspects vendor/composer/platform_check.php for installed PHP requirements.
func DetectPlatformCheckPHPVersion(projectDir string) string {
	candidatePaths := []string{
		filepath.Join(projectDir, "vendor", "composer", "platform_check.php"),
		filepath.Join(projectDir, "backend", "vendor", "composer", "platform_check.php"),
	}
	for _, p := range candidatePaths {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		content := string(data)
		matches := phpPlatformRegex.FindAllStringSubmatch(content, -1)
		for _, m := range matches {
			if len(m) == 2 {
				id, err := strconv.Atoi(m[1])
				if err == nil && id > 0 {
					var major, minor int
					if id >= 10000 {
						major = id / 10000
						minor = (id % 10000) / 100
					} else if id >= 100 {
						major = id / 100
						minor = id % 100
					}
					if major >= 7 {
						return fmt.Sprintf("%d.%d", major, minor)
					}
				}
			}
		}
	}
	return ""
}

// DetectProjectPHPVersion detects the required PHP version from:
// 0. vendor/composer/platform_check.php (installed dependencies)
// 1. .php-version file
// 2. .laragal file
// 3. composer.json require.php
// 4. Fallback to defaultPHP
func DetectProjectPHPVersion(projectDir string, defaultPHP string) (string, int) {
	// 0. Check vendor/composer/platform_check.php
	if platformVer := DetectPlatformCheckPHPVersion(projectDir); platformVer != "" {
		return platformVer, PHPPortForVersion(platformVer)
	}

	// 1. Check .php-version file
	phpVerFile := filepath.Join(projectDir, ".php-version")
	if fileExists(phpVerFile) {
		if data, err := os.ReadFile(phpVerFile); err == nil {
			trimmed := strings.TrimSpace(string(data))
			if trimmed != "" {
				norm := NormalizePHPVersion(trimmed)
				return norm, PHPPortForVersion(norm)
			}
		}
	}

	// 2. Check .laragal file
	laragalFile := filepath.Join(projectDir, ".laragal")
	if fileExists(laragalFile) {
		if data, err := os.ReadFile(laragalFile); err == nil {
			trimmed := strings.TrimSpace(string(data))
			if trimmed != "" {
				var lcfg struct {
					PHP string `json:"php"`
				}
				if err := json.Unmarshal(data, &lcfg); err == nil && lcfg.PHP != "" {
					norm := NormalizePHPVersion(lcfg.PHP)
					return norm, PHPPortForVersion(norm)
				}
				norm := NormalizePHPVersion(trimmed)
				return norm, PHPPortForVersion(norm)
			}
		}
	}

	// 3. Check composer.json require.php
	composerPath := filepath.Join(projectDir, "composer.json")
	if fileExists(composerPath) {
		if detected := DetectComposerPHPVersion(composerPath); detected != "" {
			return detected, PHPPortForVersion(detected)
		}
	}

	// 4. Fallback to defaultPHP
	normDefault := NormalizePHPVersion(defaultPHP)
	return normDefault, PHPPortForVersion(normDefault)
}
