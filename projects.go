package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/laragal/laragal/internal/config"
	"github.com/laragal/laragal/internal/hosts"
	"github.com/laragal/laragal/internal/projects"
	"github.com/laragal/laragal/internal/services/caddy"
	"github.com/laragal/laragal/internal/services/php"
)

func (a *App) GetSites() []caddy.SiteDef {
	a.sitesMu.RLock()
	if len(a.sites) == 0 {
		a.sitesMu.RUnlock()
		return a.ScanProjects()
	}
	defer a.sitesMu.RUnlock()
	res := make([]caddy.SiteDef, len(a.sites))
	copy(res, a.sites)
	return res
}

func (a *App) AddSite(domain string, rootPath string, phpVersion string) error {
	domain = strings.TrimSpace(domain)
	if !strings.HasSuffix(domain, a.cfg.DomainSuffix) {
		domain += a.cfg.DomainSuffix
	}

	phpPort := php.AssignPortForVersion(phpVersion)

	for _, s := range a.sites {
		if s.Domain == domain {
			return fmt.Errorf("site %s already exists", domain)
		}
	}

	newSite := caddy.SiteDef{
		Name:        strings.TrimSuffix(domain, a.cfg.DomainSuffix),
		Domain:      domain,
		Path:        filepath.Dir(rootPath),
		RootPath:    rootPath,
		PHPPort:     phpPort,
		PHPVersion:  phpVersion,
		ProjectType: "laravel",
		TypeLabel:   "Laravel",
		IsWeb:       true,
	}

	a.sites = append(a.sites, newSite)

	_ = a.ReloadCaddy()

	webDomains := make([]string, 0, len(a.sites))
	for _, s := range a.sites {
		if s.IsWeb && s.Domain != "" {
			webDomains = append(webDomains, s.Domain)
		}
	}
	_ = hosts.UpdateSystemHosts(webDomains)

	return nil
}

func (a *App) CreateProject(name string, projectType string, phpVersion string) error {
	projectDir := filepath.Join(a.cfg.ProjectsPath, name)
	if err := os.MkdirAll(projectDir, 0755); err != nil {
		return err
	}

	domain := name + a.cfg.DomainSuffix
	docRoot := projectDir

	if projectType == "laravel" {
		docRoot = filepath.Join(projectDir, "public")
		_ = os.MkdirAll(docRoot, 0755)

		envContent := `APP_NAME=Laravel
APP_ENV=local
APP_KEY=
APP_DEBUG=true
`
		cfg := projects.EnvConfig{
			AppURL:   fmt.Sprintf("https://%s", domain),
			DBName:   strings.ReplaceAll(name, "-", "_"),
			DBUser:   "root",
			DBPass:   "",
			MailHost: "127.0.0.1",
			MailPort: "1025",
		}
		injected := projects.InjectEnvVariables(envContent, cfg)
		_ = os.WriteFile(filepath.Join(projectDir, ".env"), []byte(injected), 0644)

		indexPHP := `<?php echo "<h1>LaraGal - Laravel App: ` + name + `</h1><p>Trusted SSL: https://` + domain + `</p>";`
		_ = os.WriteFile(filepath.Join(docRoot, "index.php"), []byte(indexPHP), 0644)
	} else {
		indexPHP := `<?php echo "<h1>LaraGal - Site: ` + name + `</h1><p>PHP Version: ` + phpVersion + `</p>";`
		_ = os.WriteFile(filepath.Join(docRoot, "index.php"), []byte(indexPHP), 0644)
	}

	if a.cfg.ProjectPHP == nil {
		a.cfg.ProjectPHP = make(map[string]string)
	}
	a.cfg.ProjectPHP[filepath.ToSlash(projectDir)] = projects.NormalizePHPVersion(phpVersion)
	if err := a.cfg.Save(a.cfgPath); err != nil {
		return err
	}

	// A full scan registers the site, starts its PHP, reloads Caddy and syncs hosts
	a.ScanProjects()
	a.saveSitesCache()
	return nil
}

// SetProjectPHPVersion updates the PHP version for a specific project, ensures the PHP FastCGI service is running, and reloads Caddy
func (a *App) SetProjectPHPVersion(projectPathOrDomain string, version string) ([]caddy.SiteDef, error) {
	normVer := projects.NormalizePHPVersion(version)
	cleanKey := filepath.ToSlash(filepath.Clean(projectPathOrDomain))

	if a.cfg.ProjectPHP == nil {
		a.cfg.ProjectPHP = make(map[string]string)
	}
	a.cfg.ProjectPHP[cleanKey] = normVer
	_ = a.cfg.Save(a.cfgPath)

	// Ensure the corresponding PHP FastCGI service is running
	_ = a.ensurePHPServiceRunning(normVer)

	// Rescan projects to update ports and reload Caddy
	sites := a.ScanProjects()
	return sites, nil
}

// SaveProjectSettings updates manual project overrides (type, docroot, proxy_port, php_version, is_ignored)
func (a *App) SaveProjectSettings(projectPath string, settings config.ProjectCustomSettings) ([]caddy.SiteDef, error) {
	cleanKey := filepath.ToSlash(filepath.Clean(projectPath))

	if a.cfg.ProjectOverrides == nil {
		a.cfg.ProjectOverrides = make(map[string]config.ProjectCustomSettings)
	}
	a.cfg.ProjectOverrides[cleanKey] = settings

	if settings.PHPVersion != "" {
		if a.cfg.ProjectPHP == nil {
			a.cfg.ProjectPHP = make(map[string]string)
		}
		a.cfg.ProjectPHP[cleanKey] = projects.NormalizePHPVersion(settings.PHPVersion)
		_ = a.ensurePHPServiceRunning(settings.PHPVersion)
	}

	_ = a.cfg.Save(a.cfgPath)

	sites := a.ScanProjects()
	return sites, nil
}
