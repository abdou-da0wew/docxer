//go:build unit

package unit

import (
	"testing"

	coretypes "github.com/neowspack/docxer/core/types"
	"github.com/neowspack/docxer/mergers"
	docstorage "github.com/neowspack/docxer/scopes/doc.storage"
)

func TestMergersSearchSite(t *testing.T) {
	dir := t.TempDir()
	store := docstorage.New(dir)

	idx := &coretypes.SiteIndex{
		Version: "2.0.0",
		SiteID:  "test-site",
		Chunks: []coretypes.Chunk{
			{
				ID:      "c1",
				SiteID:  "test-site",
				URL:     "https://example.com/page1",
				Title:   "Test Page",
				Content: "this is a test document about programming",
			},
		},
		TFIDF: coretypes.TFIDFIndex{
			DocVectors: map[string]map[string]float64{
				"c1": {"test": 1.0, "programming": 0.8},
			},
			DocFreq: map[string]int{"test": 1, "programming": 1},
			Vocabulary: map[string]int{
				"test": 0, "programming": 1,
			},
			NumDocs: 1,
			IDFCache: map[string]float64{
				"test": 1.5, "programming": 1.5,
			},
		},
		Norms: map[string]float64{
			"c1": 2.1,
		},
	}

	if err := store.SaveIndex("test-site", idx); err != nil {
		t.Fatalf("SaveIndex failed: %v", err)
	}

	results, err := mergers.SearchSite("test-site", "test", 10, store)
	if err != nil {
		t.Fatalf("SearchSite failed: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected at least one result")
	}
	if results[0].ChunkID != "c1" {
		t.Errorf("ChunkID = %q, want %q", results[0].ChunkID, "c1")
	}
	if results[0].Score <= 0 {
		t.Errorf("expected positive score, got %f", results[0].Score)
	}
}

func TestMergersSearchSiteEmptyQuery(t *testing.T) {
	dir := t.TempDir()
	store := docstorage.New(dir)

	idx := &coretypes.SiteIndex{
		Version: "2.0.0",
		SiteID:  "test-site",
		Chunks: []coretypes.Chunk{
			{
				ID:      "c1",
				SiteID:  "test-site",
				URL:     "https://example.com/page1",
				Title:   "Test Page",
				Content: "this is a test document about programming",
			},
		},
		TFIDF: coretypes.TFIDFIndex{
			DocVectors: map[string]map[string]float64{
				"c1": {"test": 1.0, "programming": 0.8},
			},
			DocFreq: map[string]int{"test": 1, "programming": 1},
			Vocabulary: map[string]int{
				"test": 0, "programming": 1,
			},
			NumDocs: 1,
			IDFCache: map[string]float64{
				"test": 1.5, "programming": 1.5,
			},
		},
		Norms: map[string]float64{
			"c1": 2.1,
		},
	}

	if err := store.SaveIndex("test-site", idx); err != nil {
		t.Fatalf("SaveIndex failed: %v", err)
	}

	results, err := mergers.SearchSite("test-site", "", 10, store)
	if err != nil {
		t.Fatalf("SearchSite with empty query failed: %v", err)
	}
	if len(results) != 0 {
		t.Errorf("expected no results for empty query, got %d", len(results))
	}
}

func TestMergersSearchSiteNotFound(t *testing.T) {
	dir := t.TempDir()
	store := docstorage.New(dir)

	results, err := mergers.SearchSite("nonexistent", "test", 10, store)
	if err != nil {
		t.Fatalf("SearchSite for nonexistent site failed: %v", err)
	}
	if len(results) != 0 {
		t.Errorf("expected no results for nonexistent site, got %d", len(results))
	}
}

func TestMergersSearchAll(t *testing.T) {
	dir := t.TempDir()
	store := docstorage.New(dir)

	idx1 := &coretypes.SiteIndex{
		Version: "2.0.0",
		SiteID:  "site-a",
		Chunks: []coretypes.Chunk{
			{
				ID:      "c1",
				SiteID:  "site-a",
				URL:     "https://example.com/a",
				Title:   "Page A",
				Content: "this is a test document about programming",
			},
		},
		TFIDF: coretypes.TFIDFIndex{
			DocVectors: map[string]map[string]float64{
				"c1": {"test": 1.0, "programming": 0.8},
			},
			DocFreq: map[string]int{"test": 1, "programming": 1},
			Vocabulary: map[string]int{
				"test": 0, "programming": 1,
			},
			NumDocs: 1,
			IDFCache: map[string]float64{
				"test": 1.5, "programming": 1.5,
			},
		},
		Norms: map[string]float64{"c1": 2.1},
	}

	idx2 := &coretypes.SiteIndex{
		Version: "2.0.0",
		SiteID:  "site-b",
		Chunks: []coretypes.Chunk{
			{
				ID:      "c2",
				SiteID:  "site-b",
				URL:     "https://example.com/b",
				Title:   "Page B",
				Content: "another test document with programming content",
			},
		},
		TFIDF: coretypes.TFIDFIndex{
			DocVectors: map[string]map[string]float64{
				"c2": {"test": 0.9, "programming": 0.7},
			},
			DocFreq: map[string]int{"test": 1, "programming": 1},
			Vocabulary: map[string]int{
				"test": 0, "programming": 1,
			},
			NumDocs: 1,
			IDFCache: map[string]float64{
				"test": 1.5, "programming": 1.5,
			},
		},
		Norms: map[string]float64{"c2": 1.8},
	}

	if err := store.SaveIndex("site-a", idx1); err != nil {
		t.Fatalf("SaveIndex site-a failed: %v", err)
	}
	if err := store.SaveIndex("site-b", idx2); err != nil {
		t.Fatalf("SaveIndex site-b failed: %v", err)
	}

	sc, err := store.AddSite("Site A", "", "", "", "", "", "")
	if err != nil {
		t.Fatalf("AddSite Site A failed: %v", err)
	}
	if sc.ID != "site-a" {
		t.Logf("Site A ID: %s", sc.ID)
	}

	sc, err = store.AddSite("Site B", "", "", "", "", "", "")
	if err != nil {
		t.Fatalf("AddSite Site B failed: %v", err)
	}
	if sc.ID != "site-b" {
		t.Logf("Site B ID: %s", sc.ID)
	}

	results, err := mergers.SearchAll("test", 10, store)
	if err != nil {
		t.Fatalf("SearchAll failed: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected at least one result from SearchAll")
	}

	siteIDs := make(map[string]bool)
	for _, r := range results {
		siteIDs[r.SiteID] = true
	}
	if !siteIDs["site-a"] {
		t.Error("expected result from site-a")
	}
	if !siteIDs["site-b"] {
		t.Error("expected result from site-b")
	}
}

func TestMergersSearchAllEmptySites(t *testing.T) {
	dir := t.TempDir()
	store := docstorage.New(dir)

	results, err := mergers.SearchAll("test", 10, store)
	if err != nil {
		t.Fatalf("SearchAll on empty store failed: %v", err)
	}
	if len(results) != 0 {
		t.Errorf("expected no results, got %d", len(results))
	}
}

func TestMergersSearchSiteNoIndex(t *testing.T) {
	dir := t.TempDir()
	store := docstorage.New(dir)

	results, err := mergers.SearchSite("no-index-site", "test", 10, store)
	if err != nil {
		t.Fatalf("SearchSite for site without index failed: %v", err)
	}
	if len(results) != 0 {
		t.Errorf("expected no results for site without index, got %d", len(results))
	}
}

func TestMergersIndexSite(t *testing.T) {
	dir := t.TempDir()
	store := docstorage.New(dir)

	page := coretypes.Page{
		URL:         "https://example.com/page1",
		Title:       "Test Page",
		Description: "A test page for indexing",
		Content:     "This is test content for the indexing process. It has enough words to create proper chunks.",
		WordCount:   16,
	}
	if err := store.SavePage("test-site", &page); err != nil {
		t.Fatalf("SavePage failed: %v", err)
	}

	index, err := mergers.IndexSite("test-site", store)
	if err != nil {
		t.Fatalf("IndexSite failed: %v", err)
	}
	if index == nil {
		t.Fatal("IndexSite returned nil index")
	}
	if index.SiteID != "test-site" {
		t.Errorf("SiteID = %q, want %q", index.SiteID, "test-site")
	}
	if index.Pages != 1 {
		t.Errorf("Pages = %d, want 1", index.Pages)
	}
	if index.TFIDF.NumDocs == 0 {
		t.Error("TFIDF.NumDocs should be > 0 after indexing")
	}
	if len(index.Norms) == 0 {
		t.Error("Norms should be non-empty after indexing")
	}
}
