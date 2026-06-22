//go:build unit

package unit

import (
	"context"
	"testing"

	"github.com/neowspack/docxer/core/config"
	coretypes "github.com/neowspack/docxer/core/types"
	"github.com/neowspack/docxer/flows"
	docstorage "github.com/neowspack/docxer/scopes/doc.storage"
)

func TestFlowsReindexSite(t *testing.T) {
	dir := t.TempDir()
	store := docstorage.New(dir)

	page := coretypes.Page{
		URL:         "https://example.com/page1",
		Title:       "Test Page",
		Description: "A test page for reindex",
		Content:     "this is test content for reindex site flow it needs enough words to create proper chunks and index them",
		WordCount:   20,
	}
	if err := store.SavePage("test-site", &page); err != nil {
		t.Fatalf("SavePage failed: %v", err)
	}

	if _, err := store.AddSite("Test Site", "", "", "", "", "", ""); err != nil {
		t.Fatalf("AddSite failed: %v", err)
	}

	err := flows.ReindexSite("test-site", store, nil)
	if err != nil {
		t.Fatalf("ReindexSite failed: %v", err)
	}
}

func TestFlowsReindexSiteInvalidID(t *testing.T) {
	dir := t.TempDir()
	store := docstorage.New(dir)

	err := flows.ReindexSite("nonexistent", store, nil)
	if err == nil {
		t.Fatal("expected error for nonexistent site, got nil")
	}
}

func TestFlowsReindexAll(t *testing.T) {
	dir := t.TempDir()
	store := docstorage.New(dir)

	for _, name := range []string{"Site A", "Site B"} {
		sc, err := store.AddSite(name, "", "", "", "", "", "")
		if err != nil {
			t.Fatalf("AddSite %s failed: %v", name, err)
		}
		page := coretypes.Page{
			URL:         "https://example.com/" + sc.ID,
			Title:       "Page for " + name,
			Description: "Test",
			Content:     "this is test content for reindex all flow it needs enough words to create proper chunks",
			WordCount:   18,
		}
		if err := store.SavePage(sc.ID, &page); err != nil {
			t.Fatalf("SavePage for %s failed: %v", sc.ID, err)
		}
	}

	err := flows.ReindexAll(store, nil)
	if err != nil {
		t.Fatalf("ReindexAll failed: %v", err)
	}
}

func TestFlowsCrawlSiteInvalidID(t *testing.T) {
	dir := t.TempDir()
	store := docstorage.New(dir)
	cfg := config.Defaults()

	ctx := context.Background()
	err := flows.CrawlSite(ctx, cfg, store, "nonexistent", nil)
	if err == nil {
		t.Fatal("expected error for nonexistent site, got nil")
	}
}

func TestFlowsCrawlAllEmptyStore(t *testing.T) {
	dir := t.TempDir()
	store := docstorage.New(dir)
	cfg := config.Defaults()

	ctx := context.Background()
	err := flows.CrawlAll(ctx, cfg, store, nil)
	if err != nil {
		t.Fatalf("CrawlAll with empty store failed: %v", err)
	}
}
