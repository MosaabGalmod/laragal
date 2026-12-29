package main

import (
	"fmt"

	"github.com/laragal/laragal/internal/winutil"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) MinimizeWindow() {
	if a.ctx != nil {
		runtime.WindowMinimise(a.ctx)
	}
}

func (a *App) ToggleMaximizeWindow() {
	if a.ctx != nil {
		runtime.WindowToggleMaximise(a.ctx)
	}
}

// CloseWindow hides the window to the background so running services (Caddy, PHP, MySQL, Mailpit) keep working
func (a *App) CloseWindow() {
	if a.ctx != nil {
		runtime.WindowHide(a.ctx)
	}
}

// QuitApp performs full application shutdown and stops background services
func (a *App) QuitApp() {
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}

// GetStartOnBoot returns whether LaraGal is set to run automatically on Windows startup.
func (a *App) GetStartOnBoot() bool {
	if a.cfg == nil {
		return false
	}
	if winutil.IsStartOnBoot("LaraGal") {
		return true
	}
	return a.cfg.StartOnBoot
}

// SetStartOnBoot enables or disables auto-starting LaraGal with Windows.
func (a *App) SetStartOnBoot(enabled bool) error {
	if a.cfg == nil {
		return fmt.Errorf("app configuration not initialized")
	}

	err := winutil.SetStartOnBoot("LaraGal", "", enabled)
	if err != nil {
		return fmt.Errorf("failed to update Windows autostart: %w", err)
	}

	a.cfg.StartOnBoot = enabled
	_ = a.cfg.Save(a.cfgPath)

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "start-on-boot-updated", enabled)
	}
	return nil
}
