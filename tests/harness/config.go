package harness

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	coreconfig "github.com/neowspack/docxer/core/config"
	coretypes "github.com/neowspack/docxer/core/types"
)

func WriteConfig(t *testing.T, dir string, cfg *coreconfig.Config) string {
	t.Helper()
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal config: %v", err)
	}
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}
	return path
}

func WriteSitesConfig(t *testing.T, dir string, sites []coretypes.SiteConfig) string {
	t.Helper()
	cfg := &coretypes.SiteConfigFile{Sites: sites}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal sites config: %v", err)
	}
	path := filepath.Join(dir, "sites.json")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("failed to create dir: %v", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("failed to write sites config: %v", err)
	}
	return path
}

func DefaultTestConfig(dataDir string) *coreconfig.Config {
	cfg := coreconfig.Defaults()
	cfg.DataDir = dataDir
	cfg.CacheSize = 5
	cfg.AI = coreconfig.AIConfig{
		BaseURL: "https://opencode.ai/zen/v1",
		Model:   "test-model",
		APIKey:  "test-key",
	}
	cfg.Serve = coreconfig.ServeConfig{
		Host: "127.0.0.1",
		Port: 9999,
	}
	return cfg
}

func SampleSites() []coretypes.SiteConfig {
	return []coretypes.SiteConfig{
		{
			ID:               "test-site-1",
			Name:             "Test Site 1",
			SitemapURL:       "https://example.com/sitemap.xml",
			BaseURL:          "https://example.com",
			DiscoverMethod:   "sitemap",
			Concurrency:      2,
			RequestDelayMs:   100,
			MaxDepth:         2,
			PagePath:         "docs",
			CreatedAt:        time.Now().Format(time.RFC3339),
		},
		{
			ID:               "test-site-2",
			Name:             "Test Site 2",
			SitemapURL:       "https://test2.org/sitemap.xml",
			BaseURL:          "https://test2.org",
			DiscoverMethod:   "sitemap",
			Concurrency:      1,
			RequestDelayMs:   200,
			MaxDepth:         1,
			PagePath:         "",
			CreatedAt:        time.Now().Format(time.RFC3339),
		},
	}
}
