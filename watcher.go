package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/laragal/laragal/internal/downloader"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// projectsSignature changes when a project folder is added, removed or gets new top-level files
func projectsSignature(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	sig := strings.Builder{}
	sig.WriteString(dir)
	for _, e := range entries {
		// os.Stat, not e.Info(): NTFS directory listings can report stale folder times
		if info, err := os.Stat(filepath.Join(dir, e.Name())); err == nil && info.IsDir() {
			fmt.Fprintf(&sig, "|%s:%d", e.Name(), info.ModTime().UnixNano())
		}
	}
	return sig.String()
}

// watchProjects rescans when the projects folder changes
// ponytail: 3s poll of one level, switch to fsnotify if deeper changes must be seen
func (a *App) watchProjects(ctx context.Context) {
	last := projectsSignature(a.cfg.ProjectsPath)
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sig := projectsSignature(a.cfg.ProjectsPath)
			if sig == last {
				continue
			}
			last = sig
			sites := a.ScanProjects()
			a.saveSitesCache()
			runtime.EventsEmit(ctx, "sites-updated", sites)
		}
	}
}

// watchUpdates checks for releases at startup, then while the app stays in the tray
func (a *App) watchUpdates(ctx context.Context) {
	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()
	for {
		runtime.EventsEmit(ctx, "runtime-updates", a.CheckRuntimeUpdates())
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// emitStage tells the UI which step of an installation is running
func (a *App) emitStage(name, stage string) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "download-stage", map[string]string{"name": name, "stage": stage})
	}
}

// runtimeDownload resolves the newest known URL, falling back to the pinned one
func (a *App) runtimeDownload(name string) (string, string, error) {
	a.updatesMu.RLock()
	updates := a.updates
	a.updatesMu.RUnlock()
	if len(updates) == 0 {
		updates = a.CheckRuntimeUpdates()
	}
	for _, u := range updates {
		if u.Name == name && u.DownloadURL != "" {
			return u.DownloadURL, u.SHA256, nil
		}
	}
	url, err := downloader.GetDownloadURL(name)
	return url, "", err
}

func verifySHA256(path, want string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, want) {
		return fmt.Errorf("checksum mismatch: expected %s, got %s", want, got)
	}
	return nil
}
