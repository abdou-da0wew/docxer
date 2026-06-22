package harness

import (
	"os"
	"path/filepath"
	"testing"
)

func TempDir(t *testing.T) string {
	t.Helper()
	return t.TempDir()
}

func TempDataDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "data")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("failed to create temp data dir: %v", err)
	}
	return dir
}

func TempConfigDir(t *testing.T) string {
	t.Helper()
	return t.TempDir()
}
