package main

import (
	"encoding/json"
	"os"
	"testing"
)

func TestAppVersionMatchesWailsConfig(t *testing.T) {
	data, err := os.ReadFile("wails.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Info struct{ ProductVersion string }
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Info.ProductVersion != appVersion {
		t.Fatalf("appVersion %s, wails.json %s", appVersion, cfg.Info.ProductVersion)
	}
}
