//go:build unit

package unit

import (
	"testing"

	"github.com/neowspack/docxer/pkg/store"
	coretypes "github.com/neowspack/docxer/core/types"
)

func TestStoreNew(t *testing.T) {
	dir := t.TempDir()
	s := store.New(dir)
	if s == nil {
		t.Fatal("New returned nil")
	}
}

func TestSaveLoadPage(t *testing.T) {
	dir := t.TempDir()
	s := store.New(dir)

	page := coretypes.Page{
		URL:         "https://example.com/test",
		Title:       "Test Page",
		Description: "A test page",
		Content:     "Test content here",
		Category:    "docs",
	}

	if err := s.SavePage("test-site", page); err != nil {
		t.Fatalf("SavePage failed: %v", err)
	}

	pages, err := s.LoadPages("test-site")
	if err != nil {
		t.Fatalf("LoadPages failed: %v", err)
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

func TestLoadPagesEmpty(t *testing.T) {
	dir := t.TempDir()
	s := store.New(dir)
	pages, err := s.LoadPages("empty-site")
	if err != nil {
		t.Fatalf("LoadPages failed: %v", err)
	}
	if len(pages) != 0 {
		t.Errorf("expected 0 pages, got %d", len(pages))
	}
}

func TestClearPages(t *testing.T) {
	dir := t.TempDir()
	s := store.New(dir)

	page := coretypes.Page{
		URL:     "https://example.com/page",
		Title:   "Page",
		Content: "Content",
	}

	if err := s.SavePage("test-site", page); err != nil {
		t.Fatalf("SavePage failed: %v", err)
	}

	if err := s.ClearPages("test-site"); err != nil {
		t.Fatalf("ClearPages failed: %v", err)
	}

	pages, err := s.LoadPages("test-site")
	if err != nil {
		t.Fatalf("LoadPages after clear failed: %v", err)
	}
	if len(pages) != 0 {
		t.Errorf("expected 0 pages after clear, got %d", len(pages))
	}
}

func TestSaveLoadIndex(t *testing.T) {
	dir := t.TempDir()
	s := store.New(dir)

	page := coretypes.Page{
		URL:       "https://example.com/doc",
		Title:     "Doc",
		Content:   "Documentation content with enough words to be meaningful for testing the indexing pipeline end to end.",
		WordCount: 15,
	}

	if err := s.SavePage("test-site", page); err != nil {
		t.Fatalf("SavePage failed: %v", err)
	}

	index, err := s.ProcessPages("test-site")
	if err != nil {
		t.Fatalf("ProcessPages failed: %v", err)
	}
	if index == nil {
		t.Fatal("ProcessPages returned nil index")
	}
	if index.SiteID != "test-site" {
		t.Errorf("SiteID: got %q, want %q", index.SiteID, "test-site")
	}
	if index.Pages != 1 {
		t.Errorf("Pages: got %d, want %d", index.Pages, 1)
	}
	if index.Version != "2.0.0" {
		t.Errorf("Version: got %q, want %q", index.Version, "2.0.0")
	}
}

func TestSavePageConcurrent(t *testing.T) {
	t.Parallel()

	dir1 := t.TempDir()
	dir2 := t.TempDir()

	t.Run("concurrent save 1", func(t *testing.T) {
		t.Parallel()
		s := store.New(dir1)
		page := coretypes.Page{
			URL:     "https://example.com/concurrent-1",
			Title:   "Concurrent 1",
			Content: "Content for concurrent save test",
		}
		if err := s.SavePage("concurrent-site", page); err != nil {
			t.Errorf("concurrent save 1 failed: %v", err)
		}
	})

	t.Run("concurrent save 2", func(t *testing.T) {
		t.Parallel()
		s := store.New(dir2)
		page := coretypes.Page{
			URL:     "https://example.com/concurrent-2",
			Title:   "Concurrent 2",
			Content: "More concurrent content",
		}
		if err := s.SavePage("concurrent-site", page); err != nil {
			t.Errorf("concurrent save 2 failed: %v", err)
		}
	})
}
