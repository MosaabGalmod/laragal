package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/laragal/laragal/internal/downloader"
	"github.com/laragal/laragal/internal/updater"
)

// RemoveRuntime deletes an unwanted runtime folder under bin. Project files and databases are untouched.
func (a *App) RemoveRuntime(name string) error {
	// The allow-list also rules out path traversal
	if !updater.IsRemovable(name) {
		return fmt.Errorf("%s: لا يمكن حذف هذه الحزمة", name)
	}
	if _, busy := a.installing.LoadOrStore(name, true); busy {
		return fmt.Errorf("%s: يوجد تنزيل أو حذف جارٍ لهذه الحزمة", name)
	}
	defer a.installing.Delete(name)

	if version, isPHP := strings.CutPrefix(name, "php-"); isPHP {
		if version == a.cfg.DefaultPHP {
			return fmt.Errorf("PHP %s هو الإصدار الافتراضي ولا يمكن حذفه", version)
		}
		var users []string
		a.sitesMu.RLock()
		for _, s := range a.sites {
			if s.IsWeb && s.PHPVersion == version {
				users = append(users, s.Name)
			}
		}
		a.sitesMu.RUnlock()
		if len(users) > 0 {
			return fmt.Errorf("PHP %s تستخدمه المشاريع: %s. غيّر إصدارها أولًا", version, strings.Join(users, "، "))
		}
	}

	dir := filepath.Join("bin", name)
	if _, err := os.Stat(dir); err != nil {
		return fmt.Errorf("%s: غير مثبّت داخل مجلد البرنامج", name)
	}
	a.markUserStopped(name)
	_ = a.supervisor.StopService(name)
	// Deleting a running version would leave a half-removed folder
	if busy := downloader.FileInUse(dir); busy != "" {
		return fmt.Errorf("%s قيد الاستخدام (%s). أوقف خوادم التطوير التي تستخدمه ثم أعد المحاولة", name, busy)
	}
	return os.RemoveAll(dir)
}
