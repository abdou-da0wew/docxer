//go:build reality

package reality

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

func TestMcpBinaryExists(t *testing.T) {
	_, err1 := exec.LookPath("mcp")
	if err1 == nil {
		return
	}
	_, err2 := os.Stat("./mcp")
	if err2 == nil {
		return
	}
	_, err3 := os.Stat("./bin/mcp")
	if err3 == nil {
		return
	}
	t.Skip("mcp binary not found in PATH, ./mcp, or ./bin/mcp")
}

func TestMcpHelp(t *testing.T) {
	cmd := exec.Command("go", "run", "./cmd/mcp", "--help")
	cmd.Dir = projectRoot()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run ./cmd/mcp --help failed: %v\n%s", err, out)
	}
}
