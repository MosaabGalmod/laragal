package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/laragal/laragal/internal/updater"
)

func TestProjectsSignatureChanges(t *testing.T) {
	root := t.TempDir()
	empty := projectsSignature(root)

	project := filepath.Join(root, "shop")
	if err := os.Mkdir(project, 0755); err != nil {
		t.Fatal(err)
	}
	added := projectsSignature(root)
	if added == empty {
		t.Fatal("new project folder must change the signature")
	}

	// composer create-project fills the folder after it was first seen
	time.Sleep(100 * time.Millisecond) // NTFS folder times are coarse
	if err := os.WriteFile(filepath.Join(project, "composer.json"), []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	if projectsSignature(root) == added {
		t.Fatal("files appearing in a project must change the signature")
	}
}

func TestRuntimeDownloadPrefersLiveRelease(t *testing.T) {
	a := &App{updates: []updater.RuntimeUpdateInfo{{Name: "caddy", DownloadURL: "https://example/new.zip", SHA256: "aa"}}}
	url, sha, err := a.runtimeDownload("caddy")
	if err != nil || url != "https://example/new.zip" || sha != "aa" {
		t.Fatalf("got %q %q %v", url, sha, err)
	}
}

func TestVerifySHA256(t *testing.T) {
	file := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(file, []byte("abc"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := verifySHA256(file, "BA7816BF8F01CFEA414140DE5DAE2223B00361A396177A9CB410FF61F20015AD"); err != nil {
		t.Fatal(err)
	}
	if verifySHA256(file, "00") == nil {
		t.Fatal("mismatch must fail")
	}
}

func TestUpgradeRuntimeRejectsDuplicate(t *testing.T) {
	a := &App{}
	a.installing.Store("caddy", true)
	if _, err := a.UpgradeRuntime("caddy"); err == nil {
		t.Fatal("a second download of the same runtime must be rejected")
	}
}
