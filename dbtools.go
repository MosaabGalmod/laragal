package main

import (
	"fmt"

	"github.com/laragal/laragal/internal/services/adminer"
	"github.com/laragal/laragal/internal/services/phpmyadmin"
)

// EnsureAdminerInstalled verifies that data/adminer/index.php is present or writes embedded release
func (a *App) EnsureAdminerInstalled() error {
	_, err := adminer.EnsureInstalled(".")
	return err
}

// OpenAdminer starts prerequisites (MySQL, PHP, Caddy) and opens Adminer in browser
func (a *App) OpenAdminer(dbName string) error {
	_ = a.EnsureAdminerInstalled()

	// 1. Ensure MySQL is running
	mysqlStatus, _ := a.supervisor.GetServiceStatus("mysql")
	if !mysqlStatus.Running && !a.IsPortListening(3306) {
		_, _ = a.ToggleService("mysql")
	}

	// 2. Ensure at least one PHP FastCGI instance is running
	phpRunning := false
	for _, v := range []string{"8.4", "8.3", "8.2", "8.1"} {
		if st, ok := a.supervisor.GetServiceStatus("php-" + v); ok && st.Running {
			phpRunning = true
			break
		}
	}
	if !phpRunning {
		defVer := a.cfg.DefaultPHP
		if defVer == "" {
			defVer = "8.4"
		}
		_ = a.ensurePHPServiceRunning(defVer)
	}

	// 3. Ensure Caddy is running
	caddyStatus, _ := a.supervisor.GetServiceStatus("caddy")
	if !caddyStatus.Running {
		_, _ = a.ToggleService("caddy")
	}

	_ = a.ReloadCaddy()

	targetURL := adminer.BuildURL("adminer"+a.cfg.DomainSuffix, 3307, dbName)
	return a.OpenBrowser(targetURL)
}

// OpenPhpMyAdmin starts prerequisites (MySQL, PHP, Caddy) and opens phpMyAdmin in browser
func (a *App) OpenPhpMyAdmin(dbName string) error {
	if !phpmyadmin.IsInstalled(".") {
		return fmt.Errorf("أداة phpMyAdmin غير مثبتة حالياً في data/phpmyadmin")
	}

	_ = phpmyadmin.EnsureConfig(".")

	if a.supervisor != nil {
		// 1. Ensure MySQL is running
		mysqlStatus, _ := a.supervisor.GetServiceStatus("mysql")
		if !mysqlStatus.Running && !a.IsPortListening(3306) {
			_, _ = a.ToggleService("mysql")
		}

		// 2. Ensure at least one PHP FastCGI instance is running
		phpRunning := false
		for _, v := range []string{"8.4", "8.3", "8.2", "8.1"} {
			if st, ok := a.supervisor.GetServiceStatus("php-" + v); ok && st.Running {
				phpRunning = true
				break
			}
		}
		if !phpRunning {
			defVer := "8.4"
			if a.cfg != nil && a.cfg.DefaultPHP != "" {
				defVer = a.cfg.DefaultPHP
			}
			_ = a.ensurePHPServiceRunning(defVer)
		}

		// 3. Ensure Caddy is running
		caddyStatus, _ := a.supervisor.GetServiceStatus("caddy")
		if !caddyStatus.Running {
			_, _ = a.ToggleService("caddy")
		}
	}

	_ = a.ReloadCaddy()

	suffix := ".test"
	if a.cfg != nil && a.cfg.DomainSuffix != "" {
		suffix = a.cfg.DomainSuffix
	}
	targetURL := phpmyadmin.BuildURL("phpmyadmin"+suffix, phpmyadmin.DefaultPort, dbName)
	return a.OpenBrowser(targetURL)
}
