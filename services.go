package main

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/laragal/laragal/internal/process"
	"github.com/laragal/laragal/internal/projects"
	"github.com/laragal/laragal/internal/services/mysql"
	"github.com/laragal/laragal/internal/winutil"
)

func (a *App) markUserStopped(name string) {
	a.userStoppedMu.Lock()
	defer a.userStoppedMu.Unlock()
	if a.userStopped == nil {
		a.userStopped = make(map[string]bool)
	}
	a.userStopped[name] = true
}

func (a *App) clearUserStopped(name string) {
	a.userStoppedMu.Lock()
	defer a.userStoppedMu.Unlock()
	if a.userStopped != nil {
		delete(a.userStopped, name)
	}
}

func (a *App) isUserStopped(name string) bool {
	a.userStoppedMu.RLock()
	defer a.userStoppedMu.RUnlock()
	if a.userStopped == nil {
		return false
	}
	return a.userStopped[name]
}

func (a *App) ensurePHPServiceRunning(version string) error {
	if a.supervisor == nil {
		return nil
	}
	normVer := projects.NormalizePHPVersion(version)
	port := projects.PHPPortForVersion(normVer)
	serviceName := fmt.Sprintf("php-%s", normVer)
	if a.isUserStopped(serviceName) {
		return nil
	}

	status, exists := a.supervisor.GetServiceStatus(serviceName)
	if exists && status.Running {
		return nil
	}

	phpExe := a.findPHPExecutableForVersion(normVer)
	if phpExe == "" {
		return fmt.Errorf("محرك PHP %s غير متوفر", normVer)
	}

	phpEnv := []string{
		"PHP_FCGI_CHILDREN=8",
		"PHP_FCGI_MAX_REQUESTS=10000",
	}
	return a.supervisor.StartServiceWithEnv(serviceName, phpExe, []string{"-b", fmt.Sprintf("127.0.0.1:%d", port)}, phpEnv, port)
}

func (a *App) StartServices() {
	phpEnv := []string{
		"PHP_FCGI_CHILDREN=8",
		"PHP_FCGI_MAX_REQUESTS=10000",
	}

	// 1. Start the default PHP; project scans start any other version in use
	def := a.resolvePHP(a.cfg.DefaultPHP)
	if exe := a.findPHPExecutableForVersion(def); exe != "" {
		port := projects.PHPPortForVersion(def)
		_ = a.supervisor.StartServiceWithEnv("php-"+def, exe, []string{"-b", fmt.Sprintf("127.0.0.1:%d", port)}, phpEnv, port)
	}

	// 2. Start Caddy on 443
	caddyExe := a.findCaddyExecutable()
	if caddyExe != "" {
		caddyDir := filepath.Join("data", "caddy")
		_ = os.MkdirAll(caddyDir, 0755)
		caddyfilePath := filepath.Join(caddyDir, "Caddyfile")
		if _, err := os.Stat(caddyfilePath); os.IsNotExist(err) {
			_ = a.ReloadCaddy()
		}
		_ = a.supervisor.StartService("caddy", caddyExe, []string{"run", "--config", caddyfilePath, "--adapter", "caddyfile"}, 443)
	}

	// 3. Start Mailpit (if present)
	mailpitExe := filepath.Join("bin", "mailpit", "mailpit.exe")
	if _, err := os.Stat(mailpitExe); err == nil {
		_ = a.supervisor.StartService("mailpit", mailpitExe, []string{"--smtp-bind-addr", "127.0.0.1:1025", "--ui-bind-addr", "127.0.0.1:8025"}, 1025)
	}

	// 4. Start MySQL/MariaDB if portable binary exists and port 3306 is not in use
	if !a.IsPortListening(3306) {
		if mysqldExe := a.findMySQLExecutable(); mysqldExe != "" {
			dataDir := filepath.Join("data", "mysql")
			if err := mysql.EnsureDataDir(mysqldExe, dataDir); err == nil {
				absDataDir, _ := filepath.Abs(dataDir)
				args := []string{
					fmt.Sprintf("--datadir=%s", absDataDir),
					"--port=3306",
					"--bind-address=127.0.0.1",
					"--console",
				}
				_ = a.supervisor.StartService("mysql", mysqldExe, args, 3306)
			}
		}
	}
}

func (a *App) ToggleService(name string) (bool, error) {
	var port int
	isPHP := strings.HasPrefix(name, "php-")
	if isPHP {
		ver := strings.TrimPrefix(name, "php-")
		port = projects.PHPPortForVersion(ver)
	} else {
		switch name {
		case "caddy":
			port = 443
		case "mysql":
			port = 3306
		case "redis":
			port = 6379
		case "mailpit":
			port = 1025
		}
	}

	status, exists := a.supervisor.GetServiceStatus(name)
	isRunning := (exists && status.Running)
	if port > 0 && a.IsPortListening(port) {
		isRunning = true
	}

	// 1. If currently running or port listening -> STOP IT
	if isRunning {
		a.markUserStopped(name)
		_ = a.supervisor.StopService(name)
		if !exists && port > 0 {
			_ = winutil.KillProcessesOnPort(port)
		}
		if port > 0 {
			if !a.waitForPort(port, false, 5*time.Second) {
				return true, fmt.Errorf("تعذر إيقاف الخدمة %s: لا يزال المنفذ %d قيد الاستخدام", name, port)
			}
		}
		return false, nil
	}

	// 2. If stopped -> START IT (clean lingering port first)
	a.clearUserStopped(name)
	if port > 0 && a.IsPortListening(port) {
		_ = winutil.KillProcessesOnPort(port)
		_ = a.waitForPort(port, false, 5*time.Second)
	}

	if isPHP {
		ver := strings.TrimPrefix(name, "php-")
		phpExe := a.findPHPExecutableForVersion(ver)
		if phpExe == "" {
			return false, fmt.Errorf("محرك PHP %s غير متوفر. يرجى تنزيله من قسم الحزم المحمولة.", ver)
		}
		phpEnv := []string{
			"PHP_FCGI_CHILDREN=8",
			"PHP_FCGI_MAX_REQUESTS=10000",
		}
		err := a.supervisor.StartServiceWithEnv(name, phpExe, []string{"-b", fmt.Sprintf("127.0.0.1:%d", port)}, phpEnv, port)
		if err != nil {
			return false, err
		}
		if !a.waitForPort(port, true, 5*time.Second) {
			return false, fmt.Errorf("تعذر تشغيل الخدمة %s: لم يستجب المنفذ %d في غضون 5 ثوانٍ", name, port)
		}
		return true, nil
	}

	switch name {
	case "caddy":
		caddyExe := a.findCaddyExecutable()
		if caddyExe == "" {
			return false, fmt.Errorf("خادم Caddy غير مثبت بعد. يرجى تنزيله من قسم الحزم المحمولة.")
		}
		_ = a.ReloadCaddy()
		caddyDir := filepath.Join("data", "caddy")
		_ = os.MkdirAll(caddyDir, 0755)
		caddyfilePath := filepath.Join(caddyDir, "Caddyfile")
		err := a.supervisor.StartService("caddy", caddyExe, []string{"run", "--config", caddyfilePath, "--adapter", "caddyfile"}, 443)
		return err == nil, err

	case "mailpit":
		mailpitExe := filepath.Join("bin", "mailpit", "mailpit.exe")
		if _, err := os.Stat(mailpitExe); err != nil {
			return false, fmt.Errorf("صائد البريد Mailpit غير مثبت بعد.")
		}
		err := a.supervisor.StartService("mailpit", mailpitExe, []string{"--smtp-bind-addr", "127.0.0.1:1025", "--ui-bind-addr", "127.0.0.1:8025"}, 1025)
		return err == nil, err

	case "redis":
		redisExe := a.findRedisExecutable()
		if redisExe == "" {
			return false, fmt.Errorf("خادم Redis غير متوفر حالياً على الجهاز.")
		}
		err := a.supervisor.StartService("redis", redisExe, []string{}, 6379)
		return err == nil, err

	case "mysql":
		mysqldExe := a.findMySQLExecutable()
		if mysqldExe == "" {
			if a.IsPortListening(3306) {
				return true, nil
			}
			return false, fmt.Errorf("خادم MySQL/MariaDB المحمول غير متوفر. يمكنك تنزيله من قسم الحزم المحمولة.")
		}
		dataDir := filepath.Join("data", "mysql")
		if err := mysql.EnsureDataDir(mysqldExe, dataDir); err != nil {
			return false, fmt.Errorf("تعذر تهيئة مجلد بيانات MySQL: %w", err)
		}
		if a.IsPortListening(3306) {
			return true, nil
		}
		absDataDir, _ := filepath.Abs(dataDir)
		args := []string{
			fmt.Sprintf("--datadir=%s", absDataDir),
			"--port=3306",
			"--bind-address=127.0.0.1",
			"--console",
		}
		err := a.supervisor.StartService("mysql", mysqldExe, args, 3306)
		return err == nil, err
	}

	return false, fmt.Errorf("الخدمة %s غير معروفة", name)
}

func (a *App) CheckPortConflict(port int) string {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 200*time.Millisecond)
	if err == nil {
		_ = conn.Close()
		for _, s := range a.GetServices() {
			if s.Running && s.Port == port {
				return ""
			}
		}
		return fmt.Sprintf("تنبيه: المنفذ %d مستخدم حالياً من قِبل برنامج آخر على جهازك (مثل خادم محلي قديم).", port)
	}
	return ""
}

func (a *App) GetServices() []process.ServiceStatus {
	serviceNames := []string{"caddy", "php-8.5", "php-8.4", "php-8.3", "mysql", "redis", "mailpit"}
	result := make([]process.ServiceStatus, 0, len(serviceNames))
	for _, name := range serviceNames {
		status, _ := a.supervisor.GetServiceStatus(name)
		var port int
		if strings.HasPrefix(name, "php-") {
			ver := strings.TrimPrefix(name, "php-")
			port = projects.PHPPortForVersion(ver)
		} else {
			switch name {
			case "caddy":
				port = 443
			case "mysql":
				port = 3306
			case "redis":
				port = 6379
			case "mailpit":
				port = 1025
			}
		}
		if port > 0 && !status.Running && a.IsPortListening(port) {
			status.Running = true
			status.Port = port
		}
		result = append(result, status)
	}
	return result
}

// waitForPort waits up to timeout (polling every 100ms) for the port to reach wantListening state.
// It returns the real final state (true if the port matches wantListening, false otherwise).
func (a *App) waitForPort(port int, wantListening bool, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		if a.IsPortListening(port) == wantListening {
			return true
		}
		if time.Now().After(deadline) {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	return a.IsPortListening(port) == wantListening
}

func (a *App) IsPortListening(port int) bool {
	if port <= 0 {
		return false
	}
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 200*time.Millisecond)
	if err == nil {
		_ = conn.Close()
		return true
	}
	return false
}

// getActivePHPPort returns the port of the currently running PHP FastCGI instance, or default port
func (a *App) getActivePHPPort() int {
	if a.supervisor != nil {
		for _, v := range a.InstalledPHPVersions() {
			if st, ok := a.supervisor.GetServiceStatus("php-" + v); ok && st.Running {
				return projects.PHPPortForVersion(v)
			}
		}
	}
	defVer := "8.4"
	if a.cfg != nil && a.cfg.DefaultPHP != "" {
		defVer = a.cfg.DefaultPHP
	}
	return projects.PHPPortForVersion(a.resolvePHP(defVer))
}
