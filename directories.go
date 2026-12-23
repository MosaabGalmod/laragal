package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/laragal/laragal/internal/services/caddy"
	"github.com/laragal/laragal/internal/winutil"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// GetProjectsDirectory returns the configured projects root directory
func (a *App) GetProjectsDirectory() string {
	return a.cfg.ProjectsPath
}

// GetRecentDirectories returns the list of recently used project folders
func (a *App) GetRecentDirectories() []string {
	if len(a.cfg.RecentPaths) == 0 && a.cfg.ProjectsPath != "" {
		a.cfg.RecentPaths = []string{a.cfg.ProjectsPath}
	}
	return a.cfg.RecentPaths
}

func (a *App) addRecentDirectory(dir string) {
	cleanDir := filepath.Clean(dir)
	newRecent := []string{cleanDir}
	for _, p := range a.cfg.RecentPaths {
		if filepath.Clean(p) != cleanDir {
			newRecent = append(newRecent, p)
		}
		if len(newRecent) >= 5 {
			break
		}
	}
	a.cfg.RecentPaths = newRecent
}

// SetProjectsDirectory switches active projects directory and rescans projects
func (a *App) SetProjectsDirectory(dirPath string) ([]caddy.SiteDef, error) {
	cleanDir := filepath.Clean(dirPath)
	if err := os.MkdirAll(cleanDir, 0755); err != nil {
		return a.sites, err
	}

	a.cfg.ProjectsPath = cleanDir
	a.addRecentDirectory(cleanDir)
	_ = a.cfg.Save(a.cfgPath)

	sites := a.ScanProjects()
	return sites, nil
}

// SelectProjectsDirectory displays a directory chooser dialog with guaranteed PowerShell fallback and updates configuration
func (a *App) SelectProjectsDirectory(lang string) (string, error) {
	defaultDir := a.cfg.ProjectsPath
	if defaultDir == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			defaultDir = filepath.Join(home, "laragal", "sites")
		} else {
			defaultDir = "C:\\laragal\\sites"
		}
	}
	_ = os.MkdirAll(defaultDir, 0755)

	// In Wails runtime, if DefaultDirectory is non-empty and does NOT exist on disk,
	// OpenDirectoryDialog fails with "default directory '...' does not exist".
	// Passing an empty string bypasses Wails validation completely.
	wailsDir := defaultDir
	if _, err := os.Stat(wailsDir); err != nil {
		wailsDir = ""
	}

	dialogTitle := "اختر مجلد المشاريع"
	if strings.ToLower(strings.TrimSpace(lang)) == "en" {
		dialogTitle = "Select Projects Directory"
	}

	var selectedDir string
	var err error

	if a.ctx != nil {
		selectedDir, err = runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
			DefaultDirectory: wailsDir,
			Title:            dialogTitle,
		})
	}

	// Only trigger PowerShell fallback if the native COM dialog genuinely failed with an error.
	// If the user simply cancelled or closed the window (err == nil && selectedDir == ""), do not pop up fallback.
	if err != nil {
		safeDir := defaultDir
		if _, statErr := os.Stat(safeDir); statErr != nil {
			safeDir = ""
		}
		var psScript string
		if safeDir != "" {
			psScript = fmt.Sprintf(`Add-Type -AssemblyName System.Windows.Forms; $f = New-Object System.Windows.Forms.FolderBrowserDialog; $f.Description = '%s'; $f.SelectedPath = '%s'; if ($f.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) { Write-Output $f.SelectedPath }`, dialogTitle, strings.ReplaceAll(safeDir, `\`, `\\`))
		} else {
			psScript = fmt.Sprintf(`Add-Type -AssemblyName System.Windows.Forms; $f = New-Object System.Windows.Forms.FolderBrowserDialog; $f.Description = '%s'; if ($f.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) { Write-Output $f.SelectedPath }`, dialogTitle)
		}
		out, psErr := winutil.Command("powershell", "-NoProfile", "-Command", psScript).Output()
		if psErr == nil {
			trimmed := strings.TrimSpace(string(out))
			if trimmed != "" {
				selectedDir = trimmed
			}
		}
	}

	if selectedDir == "" {
		return "", nil
	}

	cleanDir := filepath.Clean(selectedDir)
	_ = os.MkdirAll(cleanDir, 0755)
	a.cfg.ProjectsPath = cleanDir
	a.addRecentDirectory(cleanDir)
	_ = a.cfg.Save(a.cfgPath)

	a.ScanProjects()
	return a.cfg.ProjectsPath, nil
}
