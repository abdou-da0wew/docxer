//go:build smoke

package smoke

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func projectRoot() string {
	_, file, _, _ := runtime.Caller(0)
	dir := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "."
		}
		dir = parent
	}
}

func TestBinaryCrawlHelp(t *testing.T) {
	cmd := exec.Command("go", "run", "./cmd/crawl", "--help")
	cmd.Dir = projectRoot()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run ./cmd/crawl --help failed: %v\n%s", err, out)
	}
}

func TestBinaryIndexHelp(t *testing.T) {
	cmd := exec.Command("go", "run", "./cmd/index", "--help")
	cmd.Dir = projectRoot()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run ./cmd/index --help failed: %v\n%s", err, out)
	}
}

func TestBinaryServeHelp(t *testing.T) {
	cmd := exec.Command("go", "run", "./cmd/serve", "--help")
	cmd.Dir = projectRoot()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run ./cmd/serve --help failed: %v\n%s", err, out)
	}
}

func TestBinaryMcpHelp(t *testing.T) {
	cmd := exec.Command("go", "run", "./cmd/mcp", "--help")
	cmd.Dir = projectRoot()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run ./cmd/mcp --help failed: %v\n%s", err, out)
	}
}

func TestBinaryCtlHelp(t *testing.T) {
	cmd := exec.Command("go", "run", "./cmd/ctl", "--help")
	cmd.Dir = projectRoot()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run ./cmd/ctl --help failed: %v\n%s", err, out)
	}
}

func TestBinaryCrawlInvalidSite(t *testing.T) {
	cmd := exec.Command("go", "run", "./cmd/crawl", "--site=nonexistent", "--config", "/nonexistent")
	cmd.Dir = projectRoot()
	err := cmd.Run()
	if err == nil {
		t.Error("expected non-zero exit for invalid crawl args")
	}
}
