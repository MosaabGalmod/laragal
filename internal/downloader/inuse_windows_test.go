package downloader_test

import (
	"archive/zip"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/laragal/laragal/internal/downloader"
)

// runningExe copies ping.exe into dir and keeps it running, like a dev server using php.exe
func runningExe(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(os.Getenv("SystemRoot"), "System32", "ping.exe"))
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "php.exe")
	if err := os.WriteFile(exe, data, 0755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-n", "60", "127.0.0.1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() })
	time.Sleep(300 * time.Millisecond)
	return exe
}

func TestExtractZipReplacesRunningExecutable(t *testing.T) {
	dest := t.TempDir()
	exe := runningExe(t, dest)

	if got := downloader.FileInUse(dest); got != exe {
		t.Fatalf("FileInUse = %q, want %q", got, exe)
	}

	archive := filepath.Join(t.TempDir(), "new.zip")
	f, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	entry, _ := w.Create("php.exe")
	_, _ = entry.Write([]byte("new version"))
	_ = w.Close()
	_ = f.Close()

	if err := downloader.ExtractZip(archive, dest); err != nil {
		t.Fatalf("upgrade must succeed while the old binary runs: %v", err)
	}
	if got, _ := os.ReadFile(exe); string(got) != "new version" {
		t.Fatalf("file not replaced")
	}
}
