//go:build integration

package integration

import (
	"os"
	"path/filepath"
	"testing"

	coretypes "github.com/neowspack/docxer/core/types"
	"github.com/neowspack/docxer/scopes/doc.indexer"
	"github.com/neowspack/docxer/pkg/registry"
)

func TestIntegrationRegistryInit(t *testing.T) {
	dir := t.TempDir()

	reg := registry.New(coretypes.Config{DataDir: dir})
	if err := reg.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	dataDir := filepath.Join(dir)
	if _, err := os.Stat(dataDir); os.IsNotExist(err) {
		t.Fatal("data dir should exist after Init")
	}

	sites := reg.ListSites()
	if len(sites) != 0 {
		t.Errorf("expected 0 sites after Init, got %d", len(sites))
	}
}

func TestIntegrationRegistryAddListRemoveSite(t *testing.T) {
	dir := t.TempDir()
	reg := registry.New(coretypes.Config{DataDir: dir})
	if err := reg.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	cfg, err := reg.AddSite("Test Site", "https://example.com/sitemap.xml",
		"https://example.com", "sitemap", "", "", "")
	if err != nil {
		t.Fatalf("AddSite failed: %v", err)
	}
	if cfg.ID != "test-site" {
		t.Errorf("expected ID 'test-site', got %q", cfg.ID)
	}

	sites := reg.ListSites()
	if len(sites) != 1 {
		t.Fatalf("expected 1 site after AddSite, got %d", len(sites))
	}
	if sites[0].Name != "Test Site" {
		t.Errorf("expected name 'Test Site', got %q", sites[0].Name)
	}

	if err := reg.RemoveSite("test-site"); err != nil {
		t.Fatalf("RemoveSite failed: %v", err)
	}

	sites = reg.ListSites()
	if len(sites) != 0 {
		t.Errorf("expected 0 sites after RemoveSite, got %d", len(sites))
	}

	if err := reg.RemoveSite("nonexistent"); err == nil {
		t.Error("RemoveSite on nonexistent site should return error")
	}
}

func TestIntegrationRegistrySearchAll(t *testing.T) {
	dir := t.TempDir()
	reg := registry.New(coretypes.Config{DataDir: dir})
	if err := reg.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	_, err := reg.AddSite("Search Site", "", "https://search.example.com",
		"manual", "", "", "")
	if err != nil {
		t.Fatalf("AddSite failed: %v", err)
	}

	chunks := []coretypes.Chunk{
		{ID: "ch1", SiteID: "search-site", URL: "https://search.example.com/page1",
			Title: "Page One", Content: "apple banana cherry", Tokens: 3},
		{ID: "ch2", SiteID: "search-site", URL: "https://search.example.com/page2",
			Title: "Page Two", Content: "date elderberry fig", Tokens: 3},
	}

	tfidf := docindexer.BuildTFIDF(chunks)
	norms := docindexer.PrecomputeNorms(tfidf)

	idx := &coretypes.SiteIndex{
		Version:     "2.0.0",
		SiteID:      "search-site",
		Pages:       2,
		TotalChunks: 2,
		TotalWords:  6,
		Chunks:      chunks,
		TFIDF:       *tfidf,
		Norms:       norms,
	}

	if err := reg.SaveIndex("search-site", idx); err != nil {
		t.Fatalf("SaveIndex failed: %v", err)
	}

	results, tookMs := reg.SearchAll([]string{}, coretypes.SearchQuery{Text: "apple", Limit: 10})
	if len(results) == 0 {
		t.Fatal("SearchAll returned 0 results, expected at least 1")
	}
	if tookMs < 0 {
		t.Error("SearchAll took negative time")
	}
	if results[0].ChunkID != "ch1" {
		t.Errorf("top result ChunkID: got %q, want %q", results[0].ChunkID, "ch1")
	}
}

func TestIntegrationRegistryGetStats(t *testing.T) {
	dir := t.TempDir()
	reg := registry.New(coretypes.Config{DataDir: dir})
	if err := reg.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	stats := reg.GetStats()
	if stats == nil {
		t.Fatal("GetStats returned nil")
	}
	if stats.Version != "2.0.0" {
		t.Errorf("Version: got %q, want %q", stats.Version, "2.0.0")
	}
	if stats.TotalSites != 0 {
		t.Errorf("expected 0 TotalSites, got %d", stats.TotalSites)
	}

	_, err := reg.AddSite("Stats Site", "", "", "", "", "", "")
	if err != nil {
		t.Fatalf("AddSite failed: %v", err)
	}

	stats = reg.GetStats()
	if stats.TotalSites != 1 {
		t.Errorf("expected 1 TotalSites, got %d", stats.TotalSites)
	}

	chunks := []coretypes.Chunk{
		{ID: "st1", SiteID: "stats-site", URL: "https://stats.example.com/p",
			Title: "Stats Page", Content: "some stats content for testing", Tokens: 5},
	}
	tfidf := docindexer.BuildTFIDF(chunks)
	norms := docindexer.PrecomputeNorms(tfidf)

	idx := &coretypes.SiteIndex{
		Version:     "2.0.0",
		SiteID:      "stats-site",
		Pages:       1,
		TotalChunks: 1,
		TotalWords:  5,
		Chunks:      chunks,
		TFIDF:       *tfidf,
		Norms:       norms,
	}

	if err := reg.SaveIndex("stats-site", idx); err != nil {
		t.Fatalf("SaveIndex failed: %v", err)
	}

	stats = reg.GetStats()
	if stats.TotalPages != 1 {
		t.Errorf("expected 1 TotalPage, got %d", stats.TotalPages)
	}
	if stats.TotalChunks != 1 {
		t.Errorf("expected 1 TotalChunks, got %d", stats.TotalChunks)
	}
	if stats.TotalWords != 5 {
		t.Errorf("expected 5 TotalWords, got %d", stats.TotalWords)
	}
}

func TestIntegrationRegistryClose(t *testing.T) {
	dir := t.TempDir()
	reg := registry.New(coretypes.Config{DataDir: dir})
	if err := reg.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	_, err := reg.AddSite("Close Test", "", "", "", "", "", "")
	if err != nil {
		t.Fatalf("AddSite failed: %v", err)
	}

	if err := reg.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	reg2 := registry.New(coretypes.Config{DataDir: dir})
	if err := reg2.Init(); err != nil {
		t.Fatalf("Init after Close failed: %v", err)
	}

	sites := reg2.ListSites()
	if len(sites) != 1 {
		t.Errorf("expected 1 site persisted after Close, got %d", len(sites))
	}
	if sites[0].Name != "Close Test" {
		t.Errorf("expected name 'Close Test', got %q", sites[0].Name)
	}

	if err := reg2.Close(); err != nil {
		t.Fatalf("Close on second registry failed: %v", err)
	}
}
