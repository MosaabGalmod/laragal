package main

import (
	"context"
	"time"

	"github.com/laragal/laragal/internal/updater"
)

// appVersion must match productVersion in wails.json (checked by a test)
const appVersion = "1.1.1"

// AppUpdate describes this build and the newer release, if one is published
type AppUpdate struct {
	Current string `json:"current"`
	Latest  string `json:"latest"`
	URL     string `json:"url"`
}

// CheckAppUpdate only reports; the user downloads the new build from the releases page
func (a *App) CheckAppUpdate() AppUpdate {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	return AppUpdate{appVersion, updater.NewerAppRelease(ctx, appVersion, nil), updater.AppDownloadPage}
}
