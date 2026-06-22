//go:build unit

package unit

import (
	"testing"

	"github.com/neowspack/docxer/core/types"
	"github.com/neowspack/docxer/scopes/doc.searcher"
)

func TestSearcherTokenizeBasic(t *testing.T) {
	tokens := docsearcher.Tokenize("hello world")
	if len(tokens) != 2 {
		t.Fatalf("expected 2 tokens, got %d: %v", len(tokens), tokens)
	}
	if tokens[0] != "hello" {
		t.Errorf("token[0] = %q, want %q", tokens[0], "hello")
	}
	if tokens[1] != "world" {
		t.Errorf("token[1] = %q, want %q", tokens[1], "world")
	}
}

func TestSearcherTokenizePunctuation(t *testing.T) {
	tokens := docsearcher.Tokenize("hello-world_testing")
	for _, tok := range tokens {
		if tok == "" {
			t.Errorf("empty token produced")
		}
	}
	if len(tokens) != 3 {
		t.Fatalf("expected 3 tokens (hello, world, testing), got %d: %v", len(tokens), tokens)
	}
	if tokens[2] != "testing" {
		t.Errorf("token[2] = %q, want %q", tokens[2], "testing")
	}
}

func TestSearcherTokenizeEmpty(t *testing.T) {
	tokens := docsearcher.Tokenize("")
	if len(tokens) != 0 {
		t.Errorf("expected nil/empty, got %v", tokens)
	}
}

func TestIsStopWord(t *testing.T) {
	if !docsearcher.IsStopWord("the") {
		t.Error("'the' should be a stop word")
	}
	if !docsearcher.IsStopWord("and") {
		t.Error("'and' should be a stop word")
	}
	if docsearcher.IsStopWord("golang") {
		t.Error("'golang' should not be a stop word")
	}
	if docsearcher.IsStopWord("") {
		t.Error("empty string should not be a stop word")
	}
}

func TestSearchBasic(t *testing.T) {
	idx := &types.SiteIndex{
		Chunks: []types.Chunk{
			{ID: "c1", URL: "http://example.com/page", Title: "Test", Heading: "Overview", Content: "this is a test document about programming"},
		},
		TFIDF: types.TFIDFIndex{
			DocVectors: map[string]map[string]float64{
				"c1": {"test": 1.0, "programming": 0.8},
			},
			DocFreq: map[string]int{
				"test": 1, "programming": 1,
			},
			Vocabulary: map[string]int{
				"test": 0, "programming": 1,
			},
			NumDocs: 1,
		},
		Norms: map[string]float64{
			"c1": 2.1,
		},
	}
	idx.TFIDF.IDFCache = map[string]float64{
		"test": 1.5, "programming": 1.5,
	}

	results := docsearcher.Search(idx, "test", 10)
	if len(results) == 0 {
		t.Fatal("expected at least one result")
	}
	if results[0].ChunkID != "c1" {
		t.Errorf("result chunk id = %q, want %q", results[0].ChunkID, "c1")
	}
	if results[0].Score <= 0 {
		t.Errorf("expected positive score, got %f", results[0].Score)
	}
}

func TestSearchEmptyIndex(t *testing.T) {
	idx := &types.SiteIndex{}

	results := docsearcher.Search(idx, "test", 10)
	if len(results) != 0 {
		t.Errorf("expected no results, got %d", len(results))
	}
}

func TestSearchTopN(t *testing.T) {
	idx := &types.SiteIndex{
		Chunks: []types.Chunk{
			{ID: "c1", URL: "http://example.com/1", Title: "A", Heading: "H1", Content: "doc about programming"},
			{ID: "c2", URL: "http://example.com/2", Title: "B", Heading: "H2", Content: "another programming doc"},
			{ID: "c3", URL: "http://example.com/3", Title: "C", Heading: "H3", Content: "third programming doc"},
		},
		TFIDF: types.TFIDFIndex{
			DocVectors: map[string]map[string]float64{
				"c1": {"programming": 1.0},
				"c2": {"programming": 0.9},
				"c3": {"programming": 0.8},
			},
			DocFreq: map[string]int{"programming": 1},
			Vocabulary: map[string]int{
				"programming": 0,
			},
			NumDocs: 3,
		},
		Norms: map[string]float64{
			"c1": 1.5, "c2": 1.35, "c3": 1.2,
		},
	}
	idx.TFIDF.IDFCache = map[string]float64{
		"programming": 2.0,
	}

	results := docsearcher.Search(idx, "programming", 2)
	if len(results) > 2 {
		t.Errorf("expected at most 2 results, got %d", len(results))
	}
	if len(results) == 0 {
		t.Fatal("expected at least one result for topN=2")
	}
}

func TestSearchAll(t *testing.T) {
	indexes := map[string]*types.SiteIndex{
		"site1": {
			Chunks: []types.Chunk{
				{ID: "c1", URL: "http://site1.com/page", Title: "S1", Heading: "H", Content: "site one content"},
			},
			TFIDF: types.TFIDFIndex{
				DocVectors: map[string]map[string]float64{
					"c1": {"site": 1.0},
				},
				DocFreq: map[string]int{"site": 1},
				Vocabulary: map[string]int{
					"site": 0,
				},
				NumDocs: 1,
				IDFCache: map[string]float64{
					"site": 1.5,
				},
			},
			Norms: map[string]float64{
				"c1": 1.5,
			},
		},
		"site2": {
			Chunks: []types.Chunk{
				{ID: "c2", URL: "http://site2.com/page", Title: "S2", Heading: "H", Content: "site two content"},
			},
			TFIDF: types.TFIDFIndex{
				DocVectors: map[string]map[string]float64{
					"c2": {"site": 0.9},
				},
				DocFreq: map[string]int{"site": 1},
				Vocabulary: map[string]int{
					"site": 0,
				},
				NumDocs: 1,
				IDFCache: map[string]float64{
					"site": 1.5,
				},
			},
			Norms: map[string]float64{
				"c2": 1.35,
			},
		},
	}

	results := docsearcher.SearchAll(indexes, "site", 10)
	if len(results) != 2 {
		t.Fatalf("expected 2 results across 2 sites, got %d", len(results))
	}

	siteIDs := make(map[string]bool)
	for _, r := range results {
		siteIDs[r.SiteID] = true
	}
	if !siteIDs["site1"] {
		t.Error("expected result from site1")
	}
	if !siteIDs["site2"] {
		t.Error("expected result from site2")
	}
}
