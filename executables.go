package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/laragal/laragal/internal/projects"
)

func (a *App) findCaddyExecutable() string {
	localCaddy := filepath.Join("bin", "caddy", "caddy.exe")
	if _, err := os.Stat(localCaddy); err == nil {
		return localCaddy
	}
	if path, err := exec.LookPath("caddy.exe"); err == nil {
		return path
	}
	if path, err := exec.LookPath("caddy"); err == nil {
		return path
	}
	return ""
}

func (a *App) findPHPExecutable() string {
	candidates := []string{
		filepath.Join("bin", "php-8.4", "php-cgi.exe"),
		filepath.Join("bin", "php-8.3", "php-cgi.exe"),
		filepath.Join("bin", "php", "php-cgi.exe"),
	}

	if localApp := os.Getenv("LOCALAPPDATA"); localApp != "" {
		wingetGlob := filepath.Join(localApp, "Microsoft", "WinGet", "Packages")
		if entries, err := os.ReadDir(wingetGlob); err == nil {
			for _, e := range entries {
				if strings.Contains(strings.ToLower(e.Name()), "php") {
					wingetPHP := filepath.Join(wingetGlob, e.Name(), "php-cgi.exe")
					if _, statErr := os.Stat(wingetPHP); statErr == nil {
						candidates = append(candidates, wingetPHP)
					}
				}
			}
		}
	}

	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}

	if path, err := exec.LookPath("php-cgi.exe"); err == nil {
		return path
	}
	if path, err := exec.LookPath("php-cgi"); err == nil {
		return path
	}
	return ""
}

func (a *App) findPHPExecutableForVersion(version string) string {
	engines := phpEngines()
	if exe := engines[projects.NormalizePHPVersion(version)]; exe != "" {
		return exe
	}
	// Another version is only acceptable when the user manages PHP through PATH alone
	if len(engines) == 0 {
		return a.findPHPExecutable()
	}
	return ""
}

func (a *App) findRedisExecutable() string {
	candidates := []string{
		filepath.Join("bin", "redis", "redis-server.exe"),
	}

	if localApp := os.Getenv("LOCALAPPDATA"); localApp != "" {
		wingetGlob := filepath.Join(localApp, "Microsoft", "WinGet", "Packages")
		if entries, err := os.ReadDir(wingetGlob); err == nil {
			for _, e := range entries {
				if strings.Contains(strings.ToLower(e.Name()), "redis") {
					packageDir := filepath.Join(wingetGlob, e.Name())
					subEntries, _ := os.ReadDir(packageDir)
					for _, se := range subEntries {
						if se.IsDir() {
							c := filepath.Join(packageDir, se.Name(), "redis-server.exe")
							if _, statErr := os.Stat(c); statErr == nil {
								candidates = append(candidates, c)
							}
						}
					}
					cDirect := filepath.Join(packageDir, "redis-server.exe")
					if _, statErr := os.Stat(cDirect); statErr == nil {
						candidates = append(candidates, cDirect)
					}
				}
			}
		}
	}

	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}

	if path, err := exec.LookPath("redis-server.exe"); err == nil {
		return path
	}
	if path, err := exec.LookPath("redis-server"); err == nil {
		return path
	}
	return ""
}

func (a *App) findMySQLExecutable() string {
	candidates := []string{
		filepath.Join("bin", "mysql", "bin", "mysqld.exe"),
		filepath.Join("bin", "mysql", "mysqld.exe"),
		filepath.Join("bin", "mariadb", "bin", "mysqld.exe"),
		filepath.Join("bin", "mariadb", "mysqld.exe"),
	}

	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}

	if path, err := exec.LookPath("mysqld.exe"); err == nil {
		return path
	}
	if path, err := exec.LookPath("mysqld"); err == nil {
		return path
	}
	return ""
}

func (a *App) findCaddyRootCert() string {
	candidate1 := filepath.Join("data", "caddy", "pki", "authorities", "local", "root.crt")
	if _, err := os.Stat(candidate1); err == nil {
		return candidate1
	}

	if appData := os.Getenv("APPDATA"); appData != "" {
		candidate2 := filepath.Join(appData, "caddy", "pki", "authorities", "local", "root.crt")
		if _, err := os.Stat(candidate2); err == nil {
			_ = os.MkdirAll(filepath.Dir(candidate1), 0755)
			if data, readErr := os.ReadFile(candidate2); readErr == nil {
				_ = os.WriteFile(candidate1, data, 0644)
			}
			return candidate2
		}
	}

	if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
		candidate3 := filepath.Join(localAppData, "caddy", "pki", "authorities", "local", "root.crt")
		if _, err := os.Stat(candidate3); err == nil {
			_ = os.MkdirAll(filepath.Dir(candidate1), 0755)
			if data, readErr := os.ReadFile(candidate3); readErr == nil {
				_ = os.WriteFile(candidate1, data, 0644)
			}
			return candidate3
		}
	}

	return ""
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func findExecutableCandidate(dir string, name string) string {
	candidates := []string{
		filepath.Join(dir, name+".exe"),
		filepath.Join(dir, "server.exe"),
		filepath.Join(dir, "main.exe"),
		filepath.Join(dir, "app.exe"),
		filepath.Join(dir, "target", "release", name+".exe"),
		filepath.Join(dir, "target", "debug", name+".exe"),
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}
