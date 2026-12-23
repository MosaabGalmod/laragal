package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/laragal/laragal/internal/winutil"
)

func (a *App) OpenFolder(folderPath string) error {
	cleanPath := filepath.FromSlash(folderPath)
	_ = os.MkdirAll(cleanPath, 0755)
	return winutil.Command("explorer", cleanPath).Start()
}

func (a *App) StartProjectApp(projectPath string, port int) (bool, error) {
	cleanPath := filepath.Clean(filepath.FromSlash(projectPath))
	projectName := filepath.Base(cleanPath)

	if a.IsPortListening(port) {
		return true, nil
	}

	// 1. Look for executable in project directory or build targets
	if targetExe := findExecutableCandidate(cleanPath, projectName); targetExe != "" {
		err := a.supervisor.StartServiceInDir(projectName, targetExe, []string{}, cleanPath, port)
		if err != nil {
			return false, err
		}
		// Wait up to 2 seconds for port to open
		for i := 0; i < 10; i++ {
			time.Sleep(200 * time.Millisecond)
			if a.IsPortListening(port) {
				return true, nil
			}
		}
		return true, nil
	}

	// 2. Check if Go source is available to run
	if _, err := os.Stat(filepath.Join(cleanPath, "go.mod")); err == nil {
		var runTarget string
		if _, err := os.Stat(filepath.Join(cleanPath, "cmd", "server")); err == nil {
			runTarget = "./cmd/server"
		} else {
			runTarget = "."
		}
		err := a.supervisor.StartServiceInDir(projectName, "go", []string{"run", runTarget}, cleanPath, port)
		if err != nil {
			return false, err
		}
		for i := 0; i < 15; i++ {
			time.Sleep(300 * time.Millisecond)
			if a.IsPortListening(port) {
				return true, nil
			}
		}
		return true, nil
	}

	// 3. Check for Rust application (cargo run --release)
	if _, err := os.Stat(filepath.Join(cleanPath, "Cargo.toml")); err == nil {
		err := a.supervisor.StartServiceInDir(projectName, "cargo", []string{"run", "--release"}, cleanPath, port)
		if err != nil {
			return false, err
		}
		for i := 0; i < 15; i++ {
			time.Sleep(300 * time.Millisecond)
			if a.IsPortListening(port) {
				return true, nil
			}
		}
		return true, nil
	}

	// 4. Check for .NET application (dotnet run)
	hasDotNet := false
	if entries, err := os.ReadDir(cleanPath); err == nil {
		for _, e := range entries {
			if strings.HasSuffix(strings.ToLower(e.Name()), ".csproj") || strings.HasSuffix(strings.ToLower(e.Name()), ".fsproj") {
				hasDotNet = true
				break
			}
		}
	}
	if hasDotNet || fileExists(filepath.Join(cleanPath, "Program.cs")) {
		err := a.supervisor.StartServiceInDir(projectName, "dotnet", []string{"run"}, cleanPath, port)
		if err != nil {
			return false, err
		}
		for i := 0; i < 15; i++ {
			time.Sleep(300 * time.Millisecond)
			if a.IsPortListening(port) {
				return true, nil
			}
		}
		return true, nil
	}

	// 5. Check for Python application (manage.py, main.py, app.py)
	if _, err := os.Stat(filepath.Join(cleanPath, "manage.py")); err == nil {
		portArg := fmt.Sprintf("%d", port)
		err := a.supervisor.StartServiceInDir(projectName, "python", []string{"manage.py", "runserver", portArg}, cleanPath, port)
		if err != nil {
			return false, err
		}
		for i := 0; i < 15; i++ {
			time.Sleep(300 * time.Millisecond)
			if a.IsPortListening(port) {
				return true, nil
			}
		}
		return true, nil
	}
	if _, err := os.Stat(filepath.Join(cleanPath, "main.py")); err == nil {
		err := a.supervisor.StartServiceInDir(projectName, "python", []string{"main.py"}, cleanPath, port)
		if err != nil {
			return false, err
		}
		for i := 0; i < 15; i++ {
			time.Sleep(300 * time.Millisecond)
			if a.IsPortListening(port) {
				return true, nil
			}
		}
		return true, nil
	}
	if _, err := os.Stat(filepath.Join(cleanPath, "app.py")); err == nil {
		err := a.supervisor.StartServiceInDir(projectName, "python", []string{"app.py"}, cleanPath, port)
		if err != nil {
			return false, err
		}
		for i := 0; i < 15; i++ {
			time.Sleep(300 * time.Millisecond)
			if a.IsPortListening(port) {
				return true, nil
			}
		}
		return true, nil
	}

	// 6. Check for Ruby application (bundle exec rails s or ruby app.rb)
	if _, err := os.Stat(filepath.Join(cleanPath, "Gemfile")); err == nil {
		portArg := fmt.Sprintf("%d", port)
		err := a.supervisor.StartServiceInDir(projectName, "bundle", []string{"exec", "rails", "s", "-p", portArg}, cleanPath, port)
		if err != nil {
			return false, err
		}
		for i := 0; i < 15; i++ {
			time.Sleep(300 * time.Millisecond)
			if a.IsPortListening(port) {
				return true, nil
			}
		}
		return true, nil
	}

	// 7. Check for Node.js application (package.json in project root or subservices)
	nodeDirs := []string{cleanPath}
	if entries, err := os.ReadDir(cleanPath); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				nodeDirs = append(nodeDirs, filepath.Join(cleanPath, e.Name()))
				if e.Name() == "services" || e.Name() == "apps" {
					if subEntries, err := os.ReadDir(filepath.Join(cleanPath, e.Name())); err == nil {
						for _, se := range subEntries {
							if se.IsDir() {
								nodeDirs = append(nodeDirs, filepath.Join(cleanPath, e.Name(), se.Name()))
							}
						}
					}
				}
			}
		}
	}
	for _, nDir := range nodeDirs {
		pkgFile := filepath.Join(nDir, "package.json")
		if _, err := os.Stat(pkgFile); err == nil {
			var cmdArgs []string
			if _, err := os.Stat(filepath.Join(nDir, "start-server.bat")); err == nil {
				cmdArgs = []string{"/c", filepath.Join(nDir, "start-server.bat")}
			} else {
				scriptToRun := "dev"
				if data, err := os.ReadFile(pkgFile); err == nil {
					content := string(data)
					if strings.Contains(content, "\"start\"") && !strings.Contains(content, "\"dev\"") {
						scriptToRun = "start"
					}
				}
				cmdArgs = []string{"/c", "npm", "run", scriptToRun}
			}
			err := a.supervisor.StartServiceInDir(projectName, "cmd", cmdArgs, nDir, port)
			if err != nil {
				return false, err
			}
			for i := 0; i < 20; i++ {
				time.Sleep(300 * time.Millisecond)
				if a.IsPortListening(port) {
					return true, nil
				}
			}
			return true, nil
		}
	}

	return false, fmt.Errorf("لم يتم العثور على ملف تنفيذي أو أداة تشغيل للمشروع %s", projectName)
}

func (a *App) StopProjectApp(projectName string) error {
	return a.supervisor.StopService(projectName)
}

func (a *App) OpenBrowser(targetURL string) error {
	cleanURL := strings.ToLower(targetURL)
	for _, s := range a.sites {
		if s.Domain != "" && strings.Contains(cleanURL, strings.ToLower(s.Domain)) {
			if (s.ProjectType == "go" || s.ProjectType == "proxy" || s.ProxyPort > 0) && s.ProxyPort > 0 {
				if !a.IsPortListening(s.ProxyPort) {
					_, _ = a.StartProjectApp(s.Path, s.ProxyPort)
				}
			}
			break
		}
	}

	return winutil.Command("rundll32", "url.dll,FileProtocolHandler", targetURL).Start()
}

func (a *App) OpenVSCode(folderPath string) error {
	cleanPath := filepath.FromSlash(folderPath)
	_ = os.MkdirAll(cleanPath, 0755)
	return winutil.Command("cmd", "/c", "code", cleanPath).Start()
}
