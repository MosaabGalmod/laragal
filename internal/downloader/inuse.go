package downloader

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// createReplacing opens target for writing. A binary loaded by a running process cannot be
// written on Windows but can be renamed, so it is moved aside and a new file takes its name.
func createReplacing(target string, mode fs.FileMode) (*os.File, error) {
	// copies left by earlier upgrades; still-running ones refuse deletion and are kept
	if old, err := filepath.Glob(target + ".old-*"); err == nil {
		for _, f := range old {
			_ = os.Remove(f)
		}
	}
	flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	out, err := os.OpenFile(target, flags, mode)
	if err == nil {
		return out, nil
	}
	if renameErr := os.Rename(target, fmt.Sprintf("%s.old-%d", target, time.Now().UnixNano())); renameErr != nil {
		return nil, err
	}
	return os.OpenFile(target, flags, mode)
}

// FileInUse returns the first executable or library under dir that a process is holding, or ""
func FileInUse(dir string) string {
	busy := ""
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if ext := strings.ToLower(filepath.Ext(path)); ext != ".exe" && ext != ".dll" {
			return nil
		}
		f, openErr := os.OpenFile(path, os.O_WRONLY, 0)
		if openErr != nil {
			busy = path
			return filepath.SkipAll
		}
		return f.Close()
	})
	return busy
}
