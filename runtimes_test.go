package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/laragal/laragal/internal/config"
	"github.com/laragal/laragal/internal/process"
	"github.com/laragal/laragal/internal/services/caddy"
)

func TestRemoveRuntime(t *testing.T) {
	old, _ := os.Getwd()
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(old) }()

	mkdir := func(name string) string {
		dir := filepath.Join("bin", name)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	app := &App{
		cfg:         &config.AppConfig{DefaultPHP: "8.4"},
		supervisor:  process.NewSupervisor(),
		userStopped: map[string]bool{},
		sites:       []caddy.SiteDef{{Name: "shop", PHPVersion: "8.3", IsWeb: true}},
	}

	unused, used, def, db := mkdir("php-8.1"), mkdir("php-8.3"), mkdir("php-8.4"), mkdir("mysql")

	if err := app.RemoveRuntime("php-8.1"); err != nil {
		t.Fatalf("unused version must be removed: %v", err)
	}
	if _, err := os.Stat(unused); !os.IsNotExist(err) {
		t.Fatal("folder still exists")
	}
	if err := app.RemoveRuntime("php-8.3"); err == nil || !strings.Contains(err.Error(), "shop") {
		t.Fatalf("a version used by a project must be refused with its name, got %v", err)
	}
	for name, dir := range map[string]string{"php-8.4": def, "mysql": db, "../bin": used, `php-8.3\..`: used} {
		if app.RemoveRuntime(name) == nil {
			t.Errorf("%q must be refused", name)
		}
		if _, err := os.Stat(dir); err != nil {
			t.Errorf("%q deleted %s", name, dir)
		}
	}
}

func TestRemoveRuntimeRefusesWhileRunning(t *testing.T) {
	old, _ := os.Getwd()
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(old) }()

	dir := filepath.Join("bin", "php-8.1")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(os.Getenv("SystemRoot"), "System32", "ping.exe"))
	if err != nil {
		t.Skip("Windows only")
	}
	_ = os.WriteFile(filepath.Join(dir, "a.txt"), []byte("x"), 0644)
	exe := filepath.Join(dir, "php.exe")
	if err := os.WriteFile(exe, data, 0755); err != nil {
		t.Fatal(err)
	}
	abs, _ := filepath.Abs(exe)
	cmd := exec.Command(abs, "-n", "60", "127.0.0.1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }()
	time.Sleep(300 * time.Millisecond)

	app := &App{cfg: &config.AppConfig{}, supervisor: process.NewSupervisor(), userStopped: map[string]bool{}}
	if app.RemoveRuntime("php-8.1") == nil {
		t.Fatal("must refuse to delete a running version")
	}
	// nothing may be half-deleted
	if _, err := os.Stat(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatal("folder was partially deleted")
	}
}
