package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"github.com/laragal/laragal/internal/config"
	"github.com/laragal/laragal/internal/process"
	"github.com/laragal/laragal/internal/services/caddy"
	"github.com/laragal/laragal/internal/updater"
	"github.com/laragal/laragal/internal/winutil"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx        context.Context
	cfg        *config.AppConfig
	supervisor *process.Supervisor
	sites      []caddy.SiteDef
	sitesMu    sync.RWMutex
	cfgPath       string
	userStopped   map[string]bool
	userStoppedMu sync.RWMutex
	installing    sync.Map   // runtimes being downloaded, one at a time per name
	scanMu        sync.Mutex // one project scan at a time (UI actions and the folder watcher)
	updates       []updater.RuntimeUpdateInfo
	updatesMu     sync.RWMutex
}

func NewApp() *App {
	cfgPath := "laragal.json"
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		cfg = config.NewDefaultConfig()
		_ = cfg.Save(cfgPath)
	}

	sup := process.NewSupervisor()
	app := &App{
		cfg:         cfg,
		supervisor:  sup,
		sites:       make([]caddy.SiteDef, 0),
		cfgPath:     cfgPath,
		userStopped: make(map[string]bool),
	}
	sup.OnExit = func(name string) {
		if app.ctx != nil {
			runtime.EventsEmit(app.ctx, "services-updated", app.GetServices())
		}
	}
	app.loadSitesCache()
	return app
}

func (a *App) getCacheFilePath() string {
	return filepath.Join("data", "sites_cache.json")
}

func (a *App) loadSitesCache() {
	data, err := os.ReadFile(a.getCacheFilePath())
	if err != nil {
		return
	}
	var cached []caddy.SiteDef
	if err := json.Unmarshal(data, &cached); err == nil && len(cached) > 0 {
		a.sitesMu.Lock()
		a.sites = cached
		a.sitesMu.Unlock()
	}
}

func (a *App) saveSitesCache() {
	a.sitesMu.RLock()
	count := len(a.sites)
	var data []byte
	var err error
	if count > 0 {
		data, err = json.MarshalIndent(a.sites, "", "  ")
	}
	a.sitesMu.RUnlock()

	if count == 0 || err != nil {
		return
	}
	_ = os.MkdirAll("data", 0755)
	_ = os.WriteFile(a.getCacheFilePath(), data, 0644)
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	_ = os.MkdirAll(a.cfg.ProjectsPath, 0755)
	a.initTray()

	// Sync Windows autostart state with configuration
	if a.cfg.StartOnBoot {
		if !winutil.IsStartOnBoot("LaraGal") {
			_ = winutil.SetStartOnBoot("LaraGal", "", true)
		}
	} else {
		if winutil.IsStartOnBoot("LaraGal") {
			_ = winutil.SetStartOnBoot("LaraGal", "", false)
		}
	}

	a.loadSitesCache()

	// 1. Scan projects synchronously at the start of background services goroutine so UI has sites in < 20ms and Caddyfile is written
	go func() {
		sites := a.ScanProjects()
		a.saveSitesCache()
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "sites-updated", sites)
		}

		// 2. Launch background services asynchronously (Caddyfile is already written)
		a.StartServices()
		_ = a.EnsureAdminerInstalled()
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "services-updated", a.GetServices())
		}

		// 3. Keep the UI current without a restart: new projects and new releases
		go a.watchProjects(ctx)
		go a.watchUpdates(ctx)
	}()
}

func (a *App) shutdown(ctx context.Context) {
	_ = a.supervisor.StopAll()
}
