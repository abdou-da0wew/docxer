//go:build unit

package unit

import (
	"testing"

	"github.com/neowspack/docxer/pkg/registry"
	coretypes "github.com/neowspack/docxer/core/types"
)

func TestNewRegistry(t *testing.T) {
	dir := t.TempDir()
	cfg := coretypes.Config{DataDir: dir, CacheSize: 5}
	r := registry.New(cfg)
	if r == nil {
		t.Fatal("New returned nil")
	}
}

func TestListSites(t *testing.T) {
	dir := t.TempDir()
	cfg := coretypes.Config{DataDir: dir, CacheSize: 5}
	r := registry.New(cfg)
	if err := r.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	sites := r.ListSites()
	if len(sites) != 0 {
		t.Errorf("expected 0 sites, got %d", len(sites))
	}
}

func TestGetSiteFound(t *testing.T) {
	dir := t.TempDir()
	cfg := coretypes.Config{DataDir: dir, CacheSize: 5}
	r := registry.New(cfg)
	if err := r.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	site, err := r.AddSite("Test Site", "https://example.com/sitemap.xml", "https://example.com", "sitemap", "", "", "")
	if err != nil {
		t.Fatalf("AddSite failed: %v", err)
	}
	got, ok := r.GetSite(site.ID)
	if !ok {
		t.Fatal("GetSite returned false for existing site")
	}
	if got.Name != "Test Site" {
		t.Errorf("Name: got %q, want %q", got.Name, "Test Site")
	}
}

func TestGetSiteNotFound(t *testing.T) {
	dir := t.TempDir()
	cfg := coretypes.Config{DataDir: dir, CacheSize: 5}
	r := registry.New(cfg)
	if err := r.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	_, ok := r.GetSite("nonexistent")
	if ok {
		t.Error("GetSite should return false for unknown site")
	}
}

func TestAddSite(t *testing.T) {
	dir := t.TempDir()
	cfg := coretypes.Config{DataDir: dir, CacheSize: 5}
	r := registry.New(cfg)
	if err := r.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	site, err := r.AddSite("My Site", "", "https://mysite.com", "mediawiki", "", "/wiki/", "")
	if err != nil {
		t.Fatalf("AddSite failed: %v", err)
	}
	if site == nil {
		t.Fatal("AddSite returned nil")
	}
	if site.Name != "My Site" {
		t.Errorf("Name: got %q, want %q", site.Name, "My Site")
	}
}

func TestRemoveSite(t *testing.T) {
	dir := t.TempDir()
	cfg := coretypes.Config{DataDir: dir, CacheSize: 5}
	r := registry.New(cfg)
	if err := r.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	site, err := r.AddSite("Remove Me", "", "", "", "", "", "")
	if err != nil {
		t.Fatalf("AddSite failed: %v", err)
	}
	if err := r.RemoveSite(site.ID); err != nil {
		t.Fatalf("RemoveSite failed: %v", err)
	}
	_, ok := r.GetSite(site.ID)
	if ok {
		t.Error("GetSite should return false after removal")
	}
}

func TestRemoveSiteNotFound(t *testing.T) {
	dir := t.TempDir()
	cfg := coretypes.Config{DataDir: dir, CacheSize: 5}
	r := registry.New(cfg)
	if err := r.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	err := r.RemoveSite("nonexistent")
	if err == nil {
		t.Error("RemoveSite should return error for non-existent site")
	}
}

func TestLoadIndexNotFound(t *testing.T) {
	dir := t.TempDir()
	cfg := coretypes.Config{DataDir: dir, CacheSize: 5}
	r := registry.New(cfg)
	if err := r.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	_, err := r.LoadIndex("nonexistent")
	if err == nil {
		t.Error("LoadIndex should return error for non-existent site")
	}
}

func TestGetStats(t *testing.T) {
	dir := t.TempDir()
	cfg := coretypes.Config{DataDir: dir, CacheSize: 5}
	r := registry.New(cfg)
	if err := r.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	stats := r.GetStats()
	if stats == nil {
		t.Fatal("GetStats returned nil")
	}
	if stats.Version != "2.0.0" {
		t.Errorf("Version: got %q, want %q", stats.Version, "2.0.0")
	}
}

func TestClose(t *testing.T) {
	dir := t.TempDir()
	cfg := coretypes.Config{DataDir: dir, CacheSize: 5}
	r := registry.New(cfg)
	if err := r.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
}
