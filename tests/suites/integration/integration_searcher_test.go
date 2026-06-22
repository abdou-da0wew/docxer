//go:build integration

package integration

import (
	"testing"

	coretypes "github.com/neowspack/docxer/core/types"
	"github.com/neowspack/docxer/scopes/doc.indexer"
	"github.com/neowspack/docxer/scopes/doc.searcher"
)

func TestIntegrationSearcherTokenize(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"simple words", "hello world", 2},
		{"stop words filtered", "the and is a", 0},
		{"mixed with stop words", "the quick brown fox", 3},
		{"single letters filtered", "a b c d", 0},
		{"numbers included", "version 21 point 10", 4},
		{"unicode text", "こんにちは 世界", 2},
		{"empty string", "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := docsearcher.Tokenize(tt.input)
			if len(got) != tt.want {
				t.Errorf("Tokenize(%q) returned %d tokens, want %d; got %v", tt.input, len(got), tt.want, got)
			}
		})
	}
}

func buildTestIndex(t *testing.T, siteID string, chunks []coretypes.Chunk) *coretypes.SiteIndex {
	t.Helper()
	tfidf := docindexer.BuildTFIDF(chunks)
	norms := docindexer.PrecomputeNorms(tfidf)
	return &coretypes.SiteIndex{
		Version:    "2.0.0",
		SiteID:     siteID,
		Chunks:     chunks,
		TFIDF:      *tfidf,
		Norms:      norms,
		TotalChunks: len(chunks),
	}
}

func TestIntegrationSearcherSearch(t *testing.T) {
	chunks := []coretypes.Chunk{
		{ID: "doc1", SiteID: "test", URL: "https://example.com/one", Title: "Apple Guide", Content: "apple banana cherry date", Tokens: 4},
		{ID: "doc2", SiteID: "test", URL: "https://example.com/two", Title: "Elderberry Guide", Content: "elderberry fig grape", Tokens: 3},
	}
	idx := buildTestIndex(t, "test", chunks)

	results := docsearcher.Search(idx, "apple", 10)
	if len(results) == 0 {
		t.Fatal("Search returned 0 results for 'apple', expected at least 1")
	}
	if results[0].ChunkID != "doc1" {
		t.Errorf("top result ChunkID: got %q, want %q", results[0].ChunkID, "doc1")
	}
	if results[0].Score <= 0 {
		t.Errorf("top result Score should be > 0, got %f", results[0].Score)
	}
}

func TestIntegrationSearcherSearchAll(t *testing.T) {
	chunksA := []coretypes.Chunk{
		{ID: "a1", SiteID: "site-a", URL: "https://a.example.com/doc", Title: "Alpha", Content: "alpha beta gamma", Tokens: 3},
	}
	chunksB := []coretypes.Chunk{
		{ID: "b1", SiteID: "site-b", URL: "https://b.example.com/doc", Title: "Beta", Content: "beta delta epsilon", Tokens: 3},
	}

	idxA := buildTestIndex(t, "site-a", chunksA)
	idxB := buildTestIndex(t, "site-b", chunksB)

	indexes := map[string]*coretypes.SiteIndex{
		"site-a": idxA,
		"site-b": idxB,
	}

	results := docsearcher.SearchAll(indexes, "beta", 10)
	if len(results) == 0 {
		t.Fatal("SearchAll returned 0 results for 'beta', expected at least 1")
	}

	foundSites := make(map[string]bool)
	for _, r := range results {
		foundSites[r.SiteID] = true
	}

	if !foundSites["site-a"] && !foundSites["site-b"] {
		t.Error("SearchAll should find 'beta' in at least one index")
	}
}

func TestIntegrationSearcherSearchEmpty(t *testing.T) {
	idx := buildTestIndex(t, "empty", nil)

	results := docsearcher.Search(idx, "anything", 10)
	if len(results) != 0 {
		t.Errorf("Search on empty index should return 0 results, got %d", len(results))
	}
}

func TestIntegrationSearcherSearchTopN(t *testing.T) {
	chunks := make([]coretypes.Chunk, 5)
	for i := range chunks {
		chunks[i] = coretypes.Chunk{
			ID:      "doc",
			SiteID:  "topn",
			URL:     "https://example.com/doc",
			Title:   "Doc",
			Content: "search term appears here for ranking",
			Tokens:  7,
		}
	}
	idx := buildTestIndex(t, "topn", chunks)

	results := docsearcher.Search(idx, "search", 3)
	if len(results) > 3 {
		t.Errorf("Search with topN=3 returned %d results, expected at most 3", len(results))
	}
}

func TestIntegrationSearcherCosineSimilarity(t *testing.T) {
	t.Run("empty query returns no results", func(t *testing.T) {
		chunks := []coretypes.Chunk{
			{ID: "doc1", SiteID: "cs", URL: "https://example.com/one", Title: "One", Content: "apple banana", Tokens: 2},
		}
		idx := buildTestIndex(t, "cs", chunks)
		results := docsearcher.Search(idx, "", 10)
		if len(results) != 0 {
			t.Errorf("empty query should return 0 results, got %d", len(results))
		}
	})

	t.Run("identical tokens match all docs", func(t *testing.T) {
		chunks := []coretypes.Chunk{
			{ID: "d1", SiteID: "cs", URL: "https://example.com/one", Title: "One", Content: "apple banana", Tokens: 2},
			{ID: "d2", SiteID: "cs", URL: "https://example.com/two", Title: "Two", Content: "apple banana", Tokens: 2},
		}
		idx := buildTestIndex(t, "cs", chunks)
		results := docsearcher.Search(idx, "apple", 10)
		if len(results) == 0 {
			t.Fatal("expected at least 1 result for query 'apple'")
		}
	})

	t.Run("orthogonal tokens return zero score", func(t *testing.T) {
		chunks := []coretypes.Chunk{
			{ID: "d1", SiteID: "cs", URL: "https://example.com/one", Title: "One", Content: "apple banana", Tokens: 2},
			{ID: "d2", SiteID: "cs", URL: "https://example.com/two", Title: "Two", Content: "cat dog", Tokens: 2},
		}
		idx := buildTestIndex(t, "cs", chunks)

		results := docsearcher.Search(idx, "elephant", 10)
		if results == nil {
			return
		}
		for _, r := range results {
			if r.Score > 0 {
				t.Errorf("orthogonal query 'elephant' should have zero score, got %f for %s", r.Score, r.ChunkID)
			}
		}
	})

	t.Run("single word query returns result", func(t *testing.T) {
		chunks := []coretypes.Chunk{
			{ID: "d1", SiteID: "cs", URL: "https://example.com/one", Title: "One", Content: "unique term present here", Tokens: 4},
		}
		idx := buildTestIndex(t, "cs", chunks)
		results := docsearcher.Search(idx, "unique", 10)
		if len(results) == 0 {
			t.Fatal("expected result for query matching doc content")
		}
	})
}
