//go:build unit

package unit

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/neowspack/docxer/core/config"
)

func TestDefaults(t *testing.T) {
	cfg := config.Defaults()
	if cfg == nil {
		t.Fatal("Defaults() returned nil")
	}
	if cfg.DataDir != "./data" {
		t.Errorf("DataDir: got %q, want %q", cfg.DataDir, "./data")
	}
	if cfg.CacheSize != 10 {
		t.Errorf("CacheSize: got %d, want %d", cfg.CacheSize, 10)
	}
	if cfg.AI.BaseURL != "https://opencode.ai/zen/v1/chat/completions" {
		t.Errorf("AI BaseURL: got %q, want %q", cfg.AI.BaseURL, "https://opencode.ai/zen/v1/chat/completions")
	}
	if cfg.AI.Model != "mimo-v2.5-free" {
		t.Errorf("AI Model: got %q, want %q", cfg.AI.Model, "mimo-v2.5-free")
	}
	if cfg.AI.APIKey != "public" {
		t.Errorf("AI APIKey: got %q, want %q", cfg.AI.APIKey, "public")
	}
	if cfg.AI.MaxRetries != 3 {
		t.Errorf("AI MaxRetries: got %d, want %d", cfg.AI.MaxRetries, 3)
	}
	if cfg.AI.BatchSize != 5 {
		t.Errorf("AI BatchSize: got %d, want %d", cfg.AI.BatchSize, 5)
	}
	if cfg.Serve.Host != "0.0.0.0" {
		t.Errorf("Serve Host: got %q, want %q", cfg.Serve.Host, "0.0.0.0")
	}
	if cfg.Serve.Port != 8080 {
		t.Errorf("Serve Port: got %d, want %d", cfg.Serve.Port, 8080)
	}
	if cfg.Serve.ReadTimeout != 30*time.Second {
		t.Errorf("Serve ReadTimeout: got %v, want %v", cfg.Serve.ReadTimeout, 30*time.Second)
	}
	if cfg.Serve.WriteTimeout != 30*time.Second {
		t.Errorf("Serve WriteTimeout: got %v, want %v", cfg.Serve.WriteTimeout, 30*time.Second)
	}
}

func TestLoadValidConfig(t *testing.T) {
	dir := t.TempDir()
	cfgData := `{
		"data_dir": "/tmp/test-data",
		"cache_size": 20,
		"ai": {
			"base_url": "https://custom.api.com",
			"model": "custom-model",
			"api_key": "secret-key"
		},
		"serve": {
			"host": "127.0.0.1",
			"port": 9000
		}
	}`
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(cfgData), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.DataDir != "/tmp/test-data" {
		t.Errorf("DataDir: got %q, want %q", cfg.DataDir, "/tmp/test-data")
	}
	if cfg.CacheSize != 20 {
		t.Errorf("CacheSize: got %d, want %d", cfg.CacheSize, 20)
	}
	if cfg.AI.BaseURL != "https://custom.api.com" {
		t.Errorf("AI BaseURL: got %q, want %q", cfg.AI.BaseURL, "https://custom.api.com")
	}
	if cfg.AI.Model != "custom-model" {
		t.Errorf("AI Model: got %q, want %q", cfg.AI.Model, "custom-model")
	}
	if cfg.AI.APIKey != "secret-key" {
		t.Errorf("AI APIKey: got %q, want %q", cfg.AI.APIKey, "secret-key")
	}
	if cfg.Serve.Host != "127.0.0.1" {
		t.Errorf("Serve Host: got %q, want %q", cfg.Serve.Host, "127.0.0.1")
	}
	if cfg.Serve.Port != 9000 {
		t.Errorf("Serve Port: got %d, want %d", cfg.Serve.Port, 9000)
	}
}

func TestLoadMissingFile(t *testing.T) {
	cfg, err := config.Load("/nonexistent/path/config.json")
	if err != nil {
		t.Fatalf("Load returned unexpected error for missing file: %v", err)
	}
	if cfg == nil {
		t.Fatal("Load returned nil config for missing file")
	}
}

func TestLoadEmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte{}, 0644); err != nil {
		t.Fatalf("failed to write: %v", err)
	}
	_, err := config.Load(path)
	if err == nil {
		t.Error("Load should return error for empty file")
	}
}

func TestLoadPartialConfig(t *testing.T) {
	dir := t.TempDir()
	cfgData := `{"data_dir": "/custom/data"}`
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(cfgData), 0644); err != nil {
		t.Fatalf("failed to write: %v", err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.DataDir != "/custom/data" {
		t.Errorf("DataDir: got %q, want %q", cfg.DataDir, "/custom/data")
	}
	if cfg.CacheSize != 10 {
		t.Errorf("CacheSize (default): got %d, want %d", cfg.CacheSize, 10)
	}
}

func TestLoadBadPath(t *testing.T) {
	dir := t.TempDir()
	_, err := config.Load(dir)
	if err == nil {
		t.Error("Load with directory path should return error")
	}
}

func TestLoadJSONSyntaxError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{invalid json}`), 0644); err != nil {
		t.Fatalf("failed to write: %v", err)
	}
	_, err := config.Load(path)
	if err == nil {
		t.Error("Load should return error for invalid JSON")
	}
}

func TestLoadEnvOverrides(t *testing.T) {
	dir := t.TempDir()
	cfgData := `{"data_dir": "/file/data"}`
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(cfgData), 0644); err != nil {
		t.Fatalf("failed to write: %v", err)
	}
	t.Setenv("DATA_DIR", "/env/data")
	t.Setenv("AI_MODEL", "env-model")
	t.Setenv("SERVE_PORT", "3000")
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.DataDir != "/env/data" {
		t.Errorf("DataDir: got %q, want %q", cfg.DataDir, "/env/data")
	}
	if cfg.AI.Model != "env-model" {
		t.Errorf("AI Model: got %q, want %q", cfg.AI.Model, "env-model")
	}
	if cfg.Serve.Port != 3000 {
		t.Errorf("Serve Port: got %d, want %d", cfg.Serve.Port, 3000)
	}
}

func TestLoadAIFromFile(t *testing.T) {
	dir := t.TempDir()
	cfgData := `{"ai":{"base_url":"https://custom.api.com/v2","model":"file-model"}}`
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(cfgData), 0644); err != nil {
		t.Fatalf("failed to write: %v", err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.AI.BaseURL != "https://custom.api.com/v2" {
		t.Errorf("AI BaseURL: got %q, want %q", cfg.AI.BaseURL, "https://custom.api.com/v2")
	}
	if cfg.AI.Model != "file-model" {
		t.Errorf("AI Model: got %q, want %q", cfg.AI.Model, "file-model")
	}
}

func TestLoadServeFromFile(t *testing.T) {
	dir := t.TempDir()
	cfgData := `{"serve":{"host":"10.0.0.1","port":3000}}`
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(cfgData), 0644); err != nil {
		t.Fatalf("failed to write: %v", err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Serve.Host != "10.0.0.1" {
		t.Errorf("Serve Host: got %q, want %q", cfg.Serve.Host, "10.0.0.1")
	}
	if cfg.Serve.Port != 3000 {
		t.Errorf("Serve Port: got %d, want %d", cfg.Serve.Port, 3000)
	}
}

func TestLoadWithCacheSize(t *testing.T) {
	dir := t.TempDir()
	cfgData := `{"cache_size": 50}`
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(cfgData), 0644); err != nil {
		t.Fatalf("failed to write: %v", err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.CacheSize != 50 {
		t.Errorf("CacheSize: got %d, want %d", cfg.CacheSize, 50)
	}
}

func TestLoadEnvSERVEHost(t *testing.T) {
	dir := t.TempDir()
	cfgData := `{"serve":{"host":"0.0.0.0","port":8080}}`
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(cfgData), 0644); err != nil {
		t.Fatalf("failed to write: %v", err)
	}
	t.Setenv("SERVE_HOST", "192.168.1.1")
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Serve.Host != "192.168.1.1" {
		t.Errorf("Serve Host: got %q, want %q", cfg.Serve.Host, "192.168.1.1")
	}
}

func TestLoadEnvSERVEPortInvalid(t *testing.T) {
	dir := t.TempDir()
	cfgData := `{"serve":{"port":8080}}`
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(cfgData), 0644); err != nil {
		t.Fatalf("failed to write: %v", err)
	}
	t.Setenv("SERVE_PORT", "not-a-number")
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Serve.Port != 8080 {
		t.Errorf("Serve Port should stay at file value, got %d", cfg.Serve.Port)
	}
}

func TestLoadEnvAIBasedURL(t *testing.T) {
	dir := t.TempDir()
	cfgData := `{}`
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(cfgData), 0644); err != nil {
		t.Fatalf("failed to write: %v", err)
	}
	t.Setenv("AI_BASE_URL", "https://env.api.com")
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.AI.BaseURL != "https://env.api.com" {
		t.Errorf("AI BaseURL: got %q, want %q", cfg.AI.BaseURL, "https://env.api.com")
	}
}
