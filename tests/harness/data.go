package harness

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	coretypes "github.com/neowspack/docxer/core/types"
)

func WriteSiteIndex(t *testing.T, dataDir, siteID string, idx *coretypes.SiteIndex) string {
	t.Helper()
	dir := filepath.Join(dataDir, "sites", siteID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("failed to create site dir: %v", err)
	}
	path := filepath.Join(dir, "index.json")
	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal index: %v", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("failed to write index: %v", err)
	}
	return path
}

func MinimalSiteIndex(siteID string) *coretypes.SiteIndex {
	return &coretypes.SiteIndex{
		Version:     "1",
		SiteID:      siteID,
		TotalChunks: 2,
		TotalWords:  50,
		Chunks: []coretypes.Chunk{
			{
				ID:      siteID + "-chunk-1",
				SiteID:  siteID,
				URL:     "https://example.com/page1",
				Title:   "Page 1",
				Heading: "# Introduction",
				Content: "This is the first test page with shader content.",
				Tokens:  8,
			},
			{
				ID:      siteID + "-chunk-2",
				SiteID:  siteID,
				URL:     "https://example.com/page2",
				Title:   "Page 2",
				Heading: "# Getting Started",
				Content: "This is the second page about shader lighting.",
				Tokens:  9,
			},
		},
		TFIDF: coretypes.TFIDFIndex{
			Vocabulary: map[string]int{
				"first": 1, "test": 1, "page": 2, "shader": 2,
				"content": 1, "second": 1, "about": 1, "lighting": 1,
				"getting": 1, "started": 1, "this": 2, "is": 2, "the": 2,
				"with": 1,
			},
			DocFreq: map[string]int{
				"first": 1, "test": 1, "page": 2, "shader": 2,
				"content": 1, "second": 1, "about": 1, "lighting": 1,
				"getting": 1, "started": 1, "this": 2, "is": 2, "the": 2,
				"with": 1,
			},
			DocVectors: map[string]map[string]float64{
				"0": {"first": 0.5, "test": 0.5, "page": 0.3, "shader": 0.5, "content": 0.5, "this": 0.3, "is": 0.3, "the": 0.3, "with": 0.5},
				"1": {"second": 0.5, "page": 0.3, "shader": 0.5, "about": 0.5, "lighting": 0.5, "this": 0.3, "is": 0.3, "the": 0.3, "getting": 0.5, "started": 0.5},
			},
			NumDocs:      2,
			AvgDocLength: 8.5,
		},
		PageMetadata: map[string]coretypes.PageMeta{
			"https://example.com/page1": {URL: "https://example.com/page1", Title: "Page 1", WordCount: 50},
			"https://example.com/page2": {URL: "https://example.com/page2", Title: "Page 2", WordCount: 60},
		},
	}
}

func CleanupDir(t *testing.T, dir string) {
	t.Helper()
	os.RemoveAll(dir)
}
