package projects

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func hasFilesWithExt(dir string, ext string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ext) {
			return true
		}
	}
	return false
}

func findFirstExistingDir(baseDir string, subDirs ...string) string {
	for _, sub := range subDirs {
		target := filepath.Join(baseDir, sub)
		if dirExists(target) {
			return target
		}
	}
	return baseDir
}

func parseEnvPort(dir string) int {
	envFiles := []string{".env", ".env.local", ".env.development"}
	for _, envFile := range envFiles {
		content, err := os.ReadFile(filepath.Join(dir, envFile))
		if err != nil {
			continue
		}
		lines := strings.Split(string(content), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 && strings.TrimSpace(parts[0]) == "PORT" {
				val := strings.Trim(strings.TrimSpace(parts[1]), "\"'")
				if p, err := strconv.Atoi(val); err == nil && p > 0 && p < 65536 {
					return p
				}
			}
		}
	}
	return 0
}

// CleanDomainName generates a clean, RFC-compliant domain name replacing dots and underscores
func CleanDomainName(folderName string, domainSuffix string) string {
	clean := strings.TrimSpace(folderName)
	clean = strings.ToLower(clean)
	// Replace dots, underscores, and spaces with hyphens to ensure valid single-level DNS labels
	clean = strings.ReplaceAll(clean, ".", "-")
	clean = strings.ReplaceAll(clean, "_", "-")
	clean = strings.ReplaceAll(clean, " ", "-")
	clean = strings.Trim(clean, "-")
	if clean == "" {
		clean = "app"
	}
	if !strings.HasPrefix(domainSuffix, ".") {
		domainSuffix = "." + domainSuffix
	}
	return clean + domainSuffix
}
