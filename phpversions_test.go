package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/laragal/laragal/internal/config"
)

func TestOnlyInstalledPHPIsUsed(t *testing.T) {
	old, _ := os.Getwd()
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(old) }()
	t.Setenv("LOCALAPPDATA", t.TempDir())

	for _, v := range []string{"8.5", "8.6"} {
		dir := filepath.Join("bin", "php-"+v)
		_ = os.MkdirAll(dir, 0755)
		_ = os.WriteFile(filepath.Join(dir, "php-cgi.exe"), nil, 0755)
	}
	// a folder without the engine is not an installed version
	_ = os.MkdirAll(filepath.Join("bin", "php-8.1"), 0755)

	a := &App{cfg: &config.AppConfig{DefaultPHP: "8.3"}}
	if got := a.InstalledPHPVersions(); !slices.Equal(got, []string{"8.6", "8.5"}) {
		t.Fatalf("installed = %v", got)
	}
	if exe := a.findPHPExecutableForVersion("8.4"); exe != "" {
		t.Errorf("a missing version must not silently run another build: %s", exe)
	}
	// nearest newer installed version, otherwise the newest one
	for requested, want := range map[string]string{"8.5": "8.5", "8.4": "8.5", "8.3": "8.5", "8.6": "8.6", "9.0": "8.6"} {
		if got := a.resolvePHP(requested); got != want {
			t.Errorf("resolvePHP(%s) = %s, want %s", requested, got, want)
		}
	}
}
