package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/laragal/laragal/internal/config"
	"github.com/laragal/laragal/internal/hosts"
	"github.com/laragal/laragal/internal/projects"
	"github.com/laragal/laragal/internal/services/caddy"
	"github.com/laragal/laragal/internal/services/phpmyadmin"
)

// ScanProjects scans the projects directory, identifies project types, and populates existing projects
func (a *App) ScanProjects() []caddy.SiteDef {
	a.scanMu.Lock()
	defer a.scanMu.Unlock()

	if a.cfg.ProjectsPath == "" {
		return a.sites
	}
	_ = os.MkdirAll(a.cfg.ProjectsPath, 0755)

	entries, err := os.ReadDir(a.cfg.ProjectsPath)
	if err != nil {
		return a.sites
	}

	scannedSites := make([]caddy.SiteDef, 0)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		projectName := entry.Name()
		if strings.HasPrefix(projectName, ".") || strings.HasPrefix(projectName, "$") {
			continue
		}

		projectDir := filepath.Join(a.cfg.ProjectsPath, projectName)
		detected := projects.DetectProject(projectDir, a.cfg.DefaultPHP, a.cfg.DomainSuffix)

		cleanKey := filepath.ToSlash(projectDir)
		isWeb := detected.IsWeb
		projectType := string(detected.Type)
		typeLabel := detected.TypeLabel
		docRoot := detected.DocRoot
		phpVer := detected.PHPVersion
		phpPort := detected.PHPPort
		proxyPort := detected.ProxyPort

		// 1. Check if user configured manual overrides for this project
		if a.cfg.ProjectOverrides != nil {
			var override config.ProjectCustomSettings
			var hasOverride bool
			if ov, ok := a.cfg.ProjectOverrides[cleanKey]; ok {
				override = ov
				hasOverride = true
			} else if ov, ok := a.cfg.ProjectOverrides[projectName]; ok {
				override = ov
				hasOverride = true
			} else if ov, ok := a.cfg.ProjectOverrides[detected.Domain]; ok {
				override = ov
				hasOverride = true
			}

			if hasOverride {
				if override.IsIgnored || override.Type == "non_web" {
					isWeb = false
					projectType = "non_web"
					typeLabel = "غير ويب / ملفات"
				} else {
					if override.Type != "" {
						projectType = override.Type
						isWeb = true
						switch override.Type {
						case "laravel":
							typeLabel = "Laravel"
						case "wordpress":
							typeLabel = "WordPress"
						case "php":
							typeLabel = "PHP"
						case "go":
							typeLabel = "Go"
						case "rust":
							typeLabel = "Rust"
						case "dotnet":
							typeLabel = ".NET"
						case "python":
							typeLabel = "Python"
						case "node":
							typeLabel = "Node.js"
						case "static":
							typeLabel = "HTML / ثابت"
						default:
							typeLabel = override.Type
						}
					}
					if override.DocRoot != "" {
						if filepath.IsAbs(override.DocRoot) {
							docRoot = filepath.Clean(override.DocRoot)
						} else {
							docRoot = filepath.Join(projectDir, override.DocRoot)
						}
					}
					if override.ProxyPort > 0 {
						proxyPort = override.ProxyPort
					}
					if override.PHPVersion != "" {
						phpVer = projects.NormalizePHPVersion(override.PHPVersion)
						phpPort = projects.PHPPortForVersion(phpVer)
					}
				}
			}
		}

		// 2. Standalone ProjectPHP overrides fallback
		if overrideVer, exists := a.cfg.ProjectPHP[cleanKey]; exists && overrideVer != "" {
			phpVer = projects.NormalizePHPVersion(overrideVer)
			phpPort = projects.PHPPortForVersion(phpVer)
		} else if overrideVer, exists := a.cfg.ProjectPHP[projectName]; exists && overrideVer != "" {
			phpVer = projects.NormalizePHPVersion(overrideVer)
			phpPort = projects.PHPPortForVersion(phpVer)
		} else if overrideVer, exists := a.cfg.ProjectPHP[detected.Domain]; exists && overrideVer != "" {
			phpVer = projects.NormalizePHPVersion(overrideVer)
			phpPort = projects.PHPPortForVersion(phpVer)
		}

		// Point the site at a version that exists before Caddy is written
		requested := ""
		if effective := a.resolvePHP(phpVer); phpPort > 0 && effective != phpVer {
			requested, phpVer, phpPort = phpVer, effective, projects.PHPPortForVersion(effective)
		}

		scannedSites = append(scannedSites, caddy.SiteDef{
			RequestedPHP: requested,
			Name:        detected.Name,
			Domain:      detected.Domain,
			Path:        filepath.ToSlash(detected.Path),
			RootPath:    filepath.ToSlash(docRoot),
			PHPPort:     phpPort,
			PHPVersion:  phpVer,
			ProxyPort:   proxyPort,
			ProjectType: projectType,
			TypeLabel:   typeLabel,
			IsWeb:       isWeb,
		})
	}

	a.sitesMu.Lock()
	a.sites = scannedSites
	a.sitesMu.Unlock()

	// Write Caddyfile synchronously so callers (like StartServices) always find a valid Caddyfile
	_ = a.ReloadCaddy()

	// Ensure needed PHP FastCGI instances asynchronously in background
	go func(sites []caddy.SiteDef) {
		for i := range sites {
			s := &sites[i]
			if s.IsWeb && s.PHPPort > 0 && s.PHPVersion != "" {
				_ = a.ensurePHPServiceRunning(s.PHPVersion)
			}
		}
	}(scannedSites)

	// 2. Update system hosts file asynchronously in background (prevents ipconfig /flushdns UI freezes)
	webDomains := make([]string, 0)
	for _, s := range scannedSites {
		if s.IsWeb && s.Domain != "" {
			webDomains = append(webDomains, s.Domain)
		}
	}
	suffix := ".test"
	if a.cfg != nil && a.cfg.DomainSuffix != "" {
		suffix = a.cfg.DomainSuffix
	}
	webDomains = append(webDomains, "adminer"+suffix)
	webDomains = append(webDomains, "phpmyadmin"+suffix)
	go func(domains []string) {
		_ = hosts.UpdateSystemHosts(domains)
	}(webDomains)

	return scannedSites
}

func (a *App) writeAtomicFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data, perm); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

// ReloadCaddy writes the updated Caddyfile configuration and reloads Caddy if running
func (a *App) ReloadCaddy() error {
	caddyDir := filepath.Join("data", "caddy")
	_ = os.MkdirAll(caddyDir, 0755)
	caddyfilePath := filepath.Join(caddyDir, "Caddyfile")
	absAdminerPath, _ := filepath.Abs(filepath.Join("data", "adminer"))
	adminerDomain := "adminer.test"
	if a.cfg != nil && a.cfg.DomainSuffix != "" {
		adminerDomain = "adminer" + a.cfg.DomainSuffix
	}
	adminerCfg := caddy.AdminerConfig{
		Enabled:  true,
		Domain:   adminerDomain,
		RootPath: absAdminerPath,
		PHPPort:  a.getActivePHPPort(),
		Port:     3307,
	}
	pmaCfg := caddy.PhpMyAdminConfig{}
	if phpmyadmin.IsInstalled(".") {
		_ = phpmyadmin.EnsureConfig(".")
		absPmaPath, _ := filepath.Abs(filepath.Join("data", "phpmyadmin"))
		pmaDomain := "phpmyadmin.test"
		if a.cfg != nil && a.cfg.DomainSuffix != "" {
			pmaDomain = "phpmyadmin" + a.cfg.DomainSuffix
		}
		pmaCfg = caddy.PhpMyAdminConfig{
			Enabled:  true,
			Domain:   pmaDomain,
			RootPath: absPmaPath,
			Port:     phpmyadmin.DefaultPort,
			PHPPort:  a.getActivePHPPort(),
		}
	}
	a.sitesMu.RLock()
	sites := a.sites
	a.sitesMu.RUnlock()
	caddyContent := caddy.GenerateCaddyfileWithTools(sites, 2019, adminerCfg, pmaCfg)

	if err := a.writeAtomicFile(caddyfilePath, []byte(caddyContent), 0644); err != nil {
		return err
	}

	// Also write to data/Caddyfile for standard root access
	_ = a.writeAtomicFile(filepath.Join("data", "Caddyfile"), []byte(caddyContent), 0644)

	// Attempt live reload via Caddy admin API asynchronously so it never delays UI or caller
	go func(content string) {
		req, err := http.NewRequest("POST", "http://localhost:2019/load", strings.NewReader(content))
		if err == nil {
			req.Header.Set("Content-Type", "text/caddyfile")
			client := &http.Client{Timeout: 500 * time.Millisecond}
			resp, postErr := client.Do(req)
			if postErr == nil {
				_ = resp.Body.Close()
			}
		}
	}(caddyContent)

	return nil
}

// SyncHosts synchronizes the active web domains to the Windows hosts file and flushes DNS cache
func (a *App) SyncHosts() (string, error) {
	webDomains := make([]string, 0)
	for _, s := range a.sites {
		if s.IsWeb && s.Domain != "" {
			webDomains = append(webDomains, s.Domain)
		}
	}
	suffix := ".test"
	if a.cfg != nil && a.cfg.DomainSuffix != "" {
		suffix = a.cfg.DomainSuffix
	}
	webDomains = append(webDomains, "adminer"+suffix)
	webDomains = append(webDomains, "phpmyadmin"+suffix)
	if err := hosts.UpdateSystemHosts(webDomains); err != nil {
		return "", err
	}
	if len(webDomains) == 0 {
		return "تم تنظيف ملف hosts بنجاح (لا توجد مواقع نشطة حالياً).", nil
	}

	return fmt.Sprintf("تمت مزامنة %d نطاق بنجاح مع ملف hosts المحلي وتحديث كاش DNS.", len(webDomains)), nil
}
