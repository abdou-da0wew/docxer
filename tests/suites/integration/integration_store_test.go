//go:build integration

package integration

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	coretypes "github.com/neowspack/docxer/core/types"
	docstorage "github.com/neowspack/docxer/scopes/doc.storage"
)

func tempStore(t *testing.T) (*docstorage.Store, string) {
	t.Helper()
	dir := t.TempDir()
	return docstorage.New(dir), dir
}

func TestIntegrationStoreSaveLoadPage(t *testing.T) {
	s, _ := tempStore(t)
	now := time.Now().UTC()

	page := coretypes.Page{
		URL:         "https://example.com/doc",
		Title:       "Test Page",
		Description: "A test description",
		Content:     "This is the content of the test page. It has enough words to be meaningful.",
		Headings: []coretypes.Heading{
			{Level: 1, Text: "Introduction", Content: "This is the introduction."},
			{Level: 2, Text: "Details", Content: "More detailed content here."},
		},
		Category:    "docs",
		Subcategory: "getting-started",
		CrawledAt:   now,
		WordCount:   12,
	}

	if err := s.SavePage("testsite", &page); err != nil {
		t.Fatalf("SavePage failed: %v", err)
	}

	pages, err := s.LoadPages("testsite")
	if err != nil {
		t.Fatalf("LoadPages failed: %v", err)
	}
	if len(pages) != 1 {
		t.Fatalf("expected 1 page, got %d", len(pages))
	}

	got := pages[0]
	if got.URL != page.URL {
		t.Errorf("URL: got %q, want %q", got.URL, page.URL)
	}
	if got.Title != page.Title {
		t.Errorf("Title: got %q, want %q", got.Title, page.Title)
	}
	if got.Description != page.Description {
		t.Errorf("Description: got %q, want %q", got.Description, page.Description)
	}
	if got.Content != page.Content {
		t.Errorf("Content: got %q, want %q", got.Content, page.Content)
	}
	if got.Category != page.Category {
		t.Errorf("Category: got %q, want %q", got.Category, page.Category)
	}
	if got.Subcategory != page.Subcategory {
		t.Errorf("Subcategory: got %q, want %q", got.Subcategory, page.Subcategory)
	}
	if got.WordCount != page.WordCount {
		t.Errorf("WordCount: got %d, want %d", got.WordCount, page.WordCount)
	}
	if len(got.Headings) != len(page.Headings) {
		t.Errorf("Headings length: got %d, want %d", len(got.Headings), len(page.Headings))
	}
}

func TestIntegrationStoreSaveLoadIndex(t *testing.T) {
	s, _ := tempStore(t)

	idx := &coretypes.SiteIndex{
		Version:    "2.0.0",
		SiteID:     "testidx",
		CrawledAt:  time.Now().UTC(),
		Pages:      3,
		TotalChunks: 5,
		TotalWords:  1000,
		Categories: []string{"docs", "api"},
		Chunks: []coretypes.Chunk{
			{ID: "chunk1", SiteID: "testidx", URL: "https://example.com/a", Title: "A", Content: "content a", Tokens: 2},
			{ID: "chunk2", SiteID: "testidx", URL: "https://example.com/b", Title: "B", Content: "content b", Tokens: 2},
		},
		PageMetadata: map[string]coretypes.PageMeta{
			"https://example.com/a": {URL: "https://example.com/a", Title: "A", WordCount: 10},
			"https://example.com/b": {URL: "https://example.com/b", Title: "B", WordCount: 20},
		},
	}

	if err := s.SaveIndex("testidx", idx); err != nil {
		t.Fatalf("SaveIndex failed: %v", err)
	}

	loaded, err := s.LoadIndex("testidx")
	if err != nil {
		t.Fatalf("LoadIndex failed: %v", err)
	}
	if loaded == nil {
		t.Fatal("LoadIndex returned nil")
	}

	if loaded.Version != idx.Version {
		t.Errorf("Version: got %q, want %q", loaded.Version, idx.Version)
	}
	if loaded.SiteID != idx.SiteID {
		t.Errorf("SiteID: got %q, want %q", loaded.SiteID, idx.SiteID)
	}
	if loaded.Pages != idx.Pages {
		t.Errorf("Pages: got %d, want %d", loaded.Pages, idx.Pages)
	}
	if loaded.TotalChunks != idx.TotalChunks {
		t.Errorf("TotalChunks: got %d, want %d", loaded.TotalChunks, idx.TotalChunks)
	}
	if len(loaded.Chunks) != len(idx.Chunks) {
		t.Errorf("Chunks length: got %d, want %d", len(loaded.Chunks), len(idx.Chunks))
	}
}

func TestIntegrationStoreClearPages(t *testing.T) {
	s, _ := tempStore(t)

	page := &coretypes.Page{
		URL:     "https://example.com/page",
		Title:   "Clear Test",
		Content: "Some content to clear.",
	}
	if err := s.SavePage("cleartest", page); err != nil {
		t.Fatalf("SavePage failed: %v", err)
	}

	pages, err := s.LoadPages("cleartest")
	if err != nil {
		t.Fatalf("LoadPages before clear failed: %v", err)
	}
	if len(pages) != 1 {
		t.Fatalf("expected 1 page before clear, got %d", len(pages))
	}

	if err := s.ClearPages("cleartest"); err != nil {
		t.Fatalf("ClearPages failed: %v", err)
	}

	pages, err = s.LoadPages("cleartest")
	if err != nil {
		t.Fatalf("LoadPages after clear failed: %v", err)
	}
	if len(pages) != 0 {
		t.Errorf("expected 0 pages after clear, got %d", len(pages))
	}
}

func TestIntegrationStoreAddSite(t *testing.T) {
	s, _ := tempStore(t)

	cfg, err := s.AddSite("Test Site", "https://example.com/sitemap.xml",
		"https://example.com", "sitemap", "", "", "")
	if err != nil {
		t.Fatalf("AddSite failed: %v", err)
	}
	if cfg == nil {
		t.Fatal("AddSite returned nil config")
	}
	if cfg.Name != "Test Site" {
		t.Errorf("Name: got %q, want %q", cfg.Name, "Test Site")
	}
	if cfg.SitemapURL != "https://example.com/sitemap.xml" {
		t.Errorf("SitemapURL: got %q, want %q", cfg.SitemapURL, "https://example.com/sitemap.xml")
	}
	if cfg.ID != "test-site" {
		t.Errorf("ID: got %q, want %q", cfg.ID, "test-site")
	}

	got, err := s.GetSite("test-site")
	if err != nil {
		t.Fatalf("GetSite failed: %v", err)
	}
	if got.Name != "Test Site" {
		t.Errorf("GetSite Name: got %q, want %q", got.Name, "Test Site")
	}
}

func TestIntegrationStoreRemoveSite(t *testing.T) {
	s, _ := tempStore(t)

	_, err := s.AddSite("Remove Me", "https://remove/sitemap.xml",
		"https://remove.example.com", "sitemap", "", "", "")
	if err != nil {
		t.Fatalf("AddSite failed: %v", err)
	}

	if _, err := s.GetSite("remove-me"); err != nil {
		t.Fatalf("GetSite before remove failed: %v", err)
	}

	if err := s.RemoveSite("remove-me"); err != nil {
		t.Fatalf("RemoveSite failed: %v", err)
	}

	if _, err := s.GetSite("remove-me"); err == nil {
		t.Error("GetSite after RemoveSite should return error")
	}
}

func TestIntegrationStoreProcessPages(t *testing.T) {
	s, _ := tempStore(t)

	page := &coretypes.Page{
		URL:         "https://example.com/guide",
		Title:       "Process Test",
		Description: "Testing ProcessPages",
		Content:     "This is the full content of the process test page. It has multiple words.",
		Headings: []coretypes.Heading{
			{Level: 1, Text: "Setup", Content: "How to set up the tool."},
			{Level: 2, Text: "Usage", Content: "How to use the tool effectively."},
		},
		Category:    "docs",
		Subcategory: "guide",
		WordCount:   15,
	}
	if err := s.SavePage("process-test", page); err != nil {
		t.Fatalf("SavePage failed: %v", err)
	}

	idx, err := s.ProcessPages("process-test")
	if err != nil {
		t.Fatalf("ProcessPages failed: %v", err)
	}
	if idx == nil {
		t.Fatal("ProcessPages returned nil index")
	}
	if idx.SiteID != "process-test" {
		t.Errorf("SiteID: got %q, want %q", idx.SiteID, "process-test")
	}
	if idx.Pages != 1 {
		t.Errorf("Pages: got %d, want 1", idx.Pages)
	}
	if len(idx.Chunks) == 0 {
		t.Error("ProcessPages produced 0 chunks, expected at least 1")
	}
	if len(idx.Categories) == 0 {
		t.Error("ProcessPages produced 0 categories, expected at least 1")
	}
}

func TestIntegrationStoreConcurrentSave(t *testing.T) {
	s, _ := tempStore(t)

	var wg sync.WaitGroup
	n := 10

	for i := range n {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			page := &coretypes.Page{
				URL:   "https://example.com/page",
				Title: "Concurrent Page",
				Content: "Content for concurrent save test.",
			}
			if err := s.SavePage("concurrent", page); err != nil {
				t.Errorf("concurrent SavePage %d failed: %v", i, err)
			}
		}(i)
	}
	wg.Wait()

	pages, err := s.LoadPages("concurrent")
	if err != nil {
		t.Fatalf("LoadPages after concurrent saves failed: %v", err)
	}
	if len(pages) == 0 {
		t.Error("expected at least 1 page after concurrent saves, got 0")
	}
}

func TestIntegrationStoreListSites(t *testing.T) {
	s, _ := tempStore(t)

	if _, err := s.AddSite("Alpha", "", "", "", "", "", ""); err != nil {
		t.Fatalf("AddSite Alpha failed: %v", err)
	}
	if _, err := s.AddSite("Beta", "", "", "", "", "", ""); err != nil {
		t.Fatalf("AddSite Beta failed: %v", err)
	}

	sites, err := s.ListSites()
	if err != nil {
		t.Fatalf("ListSites failed: %v", err)
	}
	if len(sites) != 2 {
		t.Fatalf("expected 2 sites, got %d", len(sites))
	}

	names := make([]string, len(sites))
	for i, site := range sites {
		names[i] = site.Name
	}
	if names[0] != "Alpha" || names[1] != "Beta" {
		t.Errorf("expected sorted names [Alpha, Beta], got %v", names)
	}
}

func TestIntegrationStorePagePersistence(t *testing.T) {
	dir := t.TempDir()

	s1 := docstorage.New(dir)
	page := &coretypes.Page{
		URL:         "https://example.com/persist",
		Title:       "Persistence Test",
		Description: "Testing data persistence across store instances",
		Content:     "This content should survive store recreation.",
		Headings:    []coretypes.Heading{{Level: 1, Text: "Intro", Content: "Intro content."}},
		Category:    "persist",
		WordCount:   8,
	}
	if err := s1.SavePage("persistent", page); err != nil {
		t.Fatalf("SavePage failed: %v", err)
	}

	s2 := docstorage.New(dir)
	pages, err := s2.LoadPages("persistent")
	if err != nil {
		t.Fatalf("LoadPages from new store failed: %v", err)
	}
	if len(pages) != 1 {
		t.Fatalf("expected 1 page, got %d", len(pages))
	}
	if pages[0].URL != page.URL {
		t.Errorf("URL: got %q, want %q", pages[0].URL, page.URL)
	}
	if pages[0].Title != page.Title {
		t.Errorf("Title: got %q, want %q", pages[0].Title, page.Title)
	}
}

func TestIntegrationStoreUnicodePaths(t *testing.T) {
	s, dir := tempStore(t)

	siteID := "über-site"
	page := &coretypes.Page{
		URL:     "https://example.com/unicode",
		Title:   "Unicode Page",
		Content: "Unicode content: こんにちは世界",
		Headings: []coretypes.Heading{
			{Level: 1, Text: "日本語", Content: "日本語のコンテンツ"},
		},
		WordCount: 5,
	}
	if err := s.SavePage(siteID, page); err != nil {
		t.Fatalf("SavePage with unicode siteID failed: %v", err)
	}

	pages, err := s.LoadPages(siteID)
	if err != nil {
		t.Fatalf("LoadPages with unicode siteID failed: %v", err)
	}
	if len(pages) != 1 {
		t.Fatalf("expected 1 page, got %d", len(pages))
	}
	if pages[0].Title != "Unicode Page" {
		t.Errorf("Title: got %q, want %q", pages[0].Title, "Unicode Page")
	}
	if len(pages[0].Headings) != 1 {
		t.Errorf("Headings: got %d, want 1", len(pages[0].Headings))
	}

	_, err = s.AddSite("über-site", "", "", "", "", "", "")
	if err != nil {
		t.Fatalf("AddSite with unicode name failed: %v", err)
	}

	configPath := filepath.Join(dir, "sites.json")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Fatal("sites.json should exist after AddSite")
	}
}
