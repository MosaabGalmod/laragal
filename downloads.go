package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/laragal/laragal/internal/certs"
	"github.com/laragal/laragal/internal/downloader"
	"github.com/laragal/laragal/internal/privilege"
	"github.com/laragal/laragal/internal/services/php"
	"github.com/laragal/laragal/internal/updater"
	"github.com/laragal/laragal/internal/winutil"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) InstallSSLTrust() (string, error) {
	rootCertPath := a.findCaddyRootCert()
	if rootCertPath == "" {
		return "لم يتم العثور على شهادة الجذر لـ Caddy بعد. يرجى تشغيل خادم Caddy أولاً لتوليدها.", nil
	}

	fingerprint, err := certs.ReadCertFingerprint(rootCertPath)
	if err != nil {
		return "", err
	}

	trusted, _ := certs.IsCertTrustedInWindowsStore(fingerprint)
	if trusted {
		return "شهادة الجذر المحلية موثوقة بالفعل في نظام ويندوز.", nil
	}

	// 1. Try native caddy trust if available
	caddyExe := a.findCaddyExecutable()
	if caddyExe != "" {
		_ = winutil.Command(caddyExe, "trust").Run()
		if trustedNow, _ := certs.IsCertTrustedInWindowsStore(fingerprint); trustedNow {
			return "تم تثبيت شهادة الجذر في متجر شهادات ويندوز بنجاح.", nil
		}
	}

	// 2. Direct certutil command
	cmdArgs := certs.BuildTrustCertCommand(rootCertPath)
	cmd := winutil.Command(cmdArgs[0], cmdArgs[1:]...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		// 3. Fallback to elevated PowerShell Import-Certificate
		elevatedCmd := privilege.BuildElevatedCertCommand(rootCertPath)
		elCmd := winutil.Command(elevatedCmd[0], elevatedCmd[1:]...)
		elOut, elErr := elCmd.CombinedOutput()
		if elErr != nil {
			return string(out) + " " + string(elOut), elErr
		}
	}

	return "تم تثبيت شهادة الجذر في متجر شهادات ويندوز بنجاح.", nil
}

func (a *App) DownloadBinary(name string) (string, error) {
	a.emitStage(name, "connecting")
	url, sha, err := a.runtimeDownload(name)
	if err != nil {
		return "", err
	}

	tempDir := filepath.Join("data", "tmp")
	_ = os.MkdirAll(tempDir, 0755)
	zipPath := filepath.Join(tempDir, fmt.Sprintf("%s.zip", name))
	destDir := filepath.Join("bin", name)

	onProgress := func(downloaded int64, total int64, percent int) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "download-progress", map[string]interface{}{
				"name":       name,
				"downloaded": downloaded,
				"total":      total,
				"percent":    percent,
			})
		}
	}

	ctx := context.Background()
	if a.ctx != nil {
		ctx = a.ctx
	}

	if strings.ToLower(name) == "adminer" {
		adminerDir := filepath.Join("data", "adminer")
		_ = os.MkdirAll(adminerDir, 0755)
		adminerPath := filepath.Join(adminerDir, "index.php")
		if err := downloader.DownloadFile(ctx, url, adminerPath, onProgress); err != nil {
			return "", err
		}
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "download-progress", map[string]interface{}{
				"name":       name,
				"downloaded": 100,
				"total":      100,
				"percent":    100,
				"completed":  true,
			})
		}
		return fmt.Sprintf("تم تنزيل وتحديث أداة Adminer بنجاح في %s", adminerPath), nil
	}

	if err := downloader.DownloadFile(ctx, url, zipPath, onProgress); err != nil {
		_ = os.Remove(zipPath)
		return "", err
	}

	if sha != "" {
		a.emitStage(name, "verifying")
		if err := verifySHA256(zipPath, sha); err != nil {
			_ = os.Remove(zipPath)
			return "", err
		}
	}

	a.emitStage(name, "installing")
	if err := downloader.ExtractZip(zipPath, destDir); err != nil {
		_ = os.Remove(zipPath)
		return "", err
	}
	_ = os.Remove(zipPath)

	if strings.HasPrefix(strings.ToLower(name), "php") {
		_ = php.EnsurePHPIni(destDir)
	}

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "download-progress", map[string]interface{}{
			"name":       name,
			"downloaded": 100,
			"total":      100,
			"percent":    100,
			"completed":  true,
		})
	}

	return fmt.Sprintf("تم تنزيل وتثبيت %s بنجاح في %s", name, destDir), nil
}

// CheckRuntimeUpdates inspects available version upgrades and security releases for managed runtimes
func (a *App) CheckRuntimeUpdates() []updater.RuntimeUpdateInfo {
	ctx := context.Background()
	if a.ctx != nil {
		ctx = a.ctx
	}
	opts := updater.CheckOptions{
		BaseBinDir: "bin",
	}
	updates := updater.CheckUpdates(ctx, opts)
	a.updatesMu.Lock()
	a.updates = updates
	a.updatesMu.Unlock()
	return updates
}

// UpgradeRuntime stops running service if active, downloads latest release, preserves configs, and restarts service
func (a *App) UpgradeRuntime(name string) (string, error) {
	if _, busy := a.installing.LoadOrStore(name, true); busy {
		return "", fmt.Errorf("%s: تنزيل هذه الحزمة جارٍ بالفعل", name)
	}
	defer a.installing.Delete(name)

	wasRunning := false
	a.emitStage(name, "stopping")
	if status, exists := a.supervisor.GetServiceStatus(name); exists && status.Running {
		wasRunning = true
		_ = a.supervisor.StopService(name)
	}

	// Processes the app did not start (e.g. artisan serve) keep the old build until restarted
	inUse := downloader.FileInUse(filepath.Join("bin", name)) != ""

	msg, err := a.DownloadBinary(name)
	if err == nil && inUse {
		msg = "restart_needed"
	}
	if err != nil {
		return "", err
	}

	if wasRunning {
		a.emitStage(name, "restarting")
		_, _ = a.ToggleService(name)
	}

	return msg, nil
}
