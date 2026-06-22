//go:build unit

package unit

import (
	"math"
	"testing"

	"github.com/neowspack/docxer/core/types"
	"github.com/neowspack/docxer/scopes/doc.indexer"
)

func TestBuildTFIDF(t *testing.T) {
	chunks := []types.Chunk{
		{ID: "c1", URL: "http://example.com/a", Content: "hello world this is a test document"},
		{ID: "c2", URL: "http://example.com/b", Content: "hello world another programming document"},
	}

	tfidf := docindexer.BuildTFIDF(chunks)
	if tfidf == nil {
		t.Fatal("BuildTFIDF returned nil")
	}

	if tfidf.NumDocs != 2 {
		t.Errorf("NumDocs = %d, want 2", tfidf.NumDocs)
	}

	if len(tfidf.DocVectors) != 2 {
		t.Errorf("DocVectors len = %d, want 2", len(tfidf.DocVectors))
	}

	if _, ok := tfidf.DocVectors["c1"]; !ok {
		t.Error("expected DocVectors for c1")
	}
	if _, ok := tfidf.DocVectors["c2"]; !ok {
		t.Error("expected DocVectors for c2")
	}

	if len(tfidf.Vocabulary) == 0 {
		t.Error("expected non-empty Vocabulary")
	}

	if tfidf.AvgDocLength <= 0 {
		t.Errorf("expected positive AvgDocLength, got %f", tfidf.AvgDocLength)
	}

	if len(tfidf.IDFCache) == 0 {
		t.Error("expected non-empty IDFCache")
	}
}

func TestBuildTFIDFEmpty(t *testing.T) {
	tfidf := docindexer.BuildTFIDF(nil)
	if tfidf == nil {
		t.Fatal("BuildTFIDF(nil) returned nil")
	}
	if tfidf.NumDocs != 0 {
		t.Errorf("NumDocs = %d, want 0", tfidf.NumDocs)
	}
	if len(tfidf.DocVectors) != 0 {
		t.Errorf("DocVectors len = %d, want 0", len(tfidf.DocVectors))
	}
	if len(tfidf.Vocabulary) != 0 {
		t.Errorf("Vocabulary len = %d, want 0", len(tfidf.Vocabulary))
	}

	tfidf2 := docindexer.BuildTFIDF([]types.Chunk{})
	if tfidf2 == nil {
		t.Fatal("BuildTFIDF([]) returned nil")
	}
	if tfidf2.NumDocs != 0 {
		t.Errorf("NumDocs = %d, want 0", tfidf2.NumDocs)
	}
}

func TestPrecomputeNorms(t *testing.T) {
	tfidf := &types.TFIDFIndex{
		DocVectors: map[string]map[string]float64{
			"c1": {"hello": 1.0, "world": 0.5},
			"c2": {"test": 0.8},
		},
		DocFreq: map[string]int{
			"hello": 1, "world": 2, "test": 1,
		},
		NumDocs: 2,
	}

	norms := docindexer.PrecomputeNorms(tfidf)
	if len(norms) != 2 {
		t.Fatalf("expected 2 norms, got %d", len(norms))
	}

	if norms["c1"] <= 0 {
		t.Errorf("expected positive norm for c1, got %f", norms["c1"])
	}
	if norms["c2"] <= 0 {
		t.Errorf("expected positive norm for c2, got %f", norms["c2"])
	}
}

func TestPrecomputeIDFCache(t *testing.T) {
	tfidf := &types.TFIDFIndex{
		DocFreq: map[string]int{
			"hello":    1,
			"world":    2,
			"unique":   1,
			"common":   3,
		},
		NumDocs: 3,
	}

	cache := docindexer.PrecomputeIDFCache(tfidf)

	expectedIDF := 1.0 + math.Log(3.0/1.0)
	if cache["hello"] != expectedIDF {
		t.Errorf("IDF for 'hello' = %f, want %f", cache["hello"], expectedIDF)
	}

	expectedIDFCommon := 1.0 + math.Log(3.0/3.0)
	if cache["common"] != expectedIDFCommon {
		t.Errorf("IDF for 'common' = %f, want %f", cache["common"], expectedIDFCommon)
	}

	if _, ok := cache["nonexistent"]; ok {
		t.Error("cache should not contain 'nonexistent'")
	}
}

func TestScoreChunk(t *testing.T) {
	chunk := &types.Chunk{
		ID:      "c1",
		URL:     "http://example.com",
		Title:   "Test Page",
		Heading: "Introduction",
		Content: "This is a reasonably long content section that should score well because it has enough text and a heading.",
	}

	score := docindexer.ScoreChunk(chunk)
	if score <= 0 {
		t.Errorf("expected positive score, got %f", score)
	}
	if score > 1.0 {
		t.Errorf("score should be capped at 1.0, got %f", score)
	}
}

func TestScoreChunkEmpty(t *testing.T) {
	chunk := &types.Chunk{
		ID:      "c_empty",
		URL:     "http://example.com",
		Heading: "",
		Content: "",
	}

	score := docindexer.ScoreChunk(chunk)
	if score > 0.3 {
		t.Errorf("expected low or zero score for empty chunk, got %f", score)
	}
}

func TestIsIrrelevant(t *testing.T) {
	tests := []struct {
		name  string
		chunk *types.Chunk
		want  bool
	}{
		{
			name:  "too short content",
			chunk: &types.Chunk{Content: "short"},
			want:  true,
		},
		{
			name:  "navigation heading",
			chunk: &types.Chunk{Content: "valid content with enough words for relevance check", Heading: "navigation sidebar"},
			want:  true,
		},
		{
			name:  "valid content",
			chunk: &types.Chunk{Content: "this is valid documentation content with many words that should not be considered irrelevant", Heading: "Getting Started"},
			want:  false,
		},
		{
			name:  "footer heading",
			chunk: &types.Chunk{Content: "some real content here for testing purposes", Heading: "footer links"},
			want:  true,
		},
		{
			name:  "too many words not enough content",
			chunk: &types.Chunk{Content: "a b c d"},
			want:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := docindexer.IsIrrelevant(tt.chunk)
			if got != tt.want {
				t.Errorf("IsIrrelevant = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTokenize(t *testing.T) {
	tokens := docindexer.Tokenize("Hello World")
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

func TestTokenizeStopWordFiltering(t *testing.T) {
	tokens := docindexer.Tokenize("the quick brown fox")
	for _, tok := range tokens {
		if tok == "the" {
			t.Error("stop word 'the' should be filtered")
		}
	}
	if len(tokens) != 3 {
		t.Errorf("expected 3 tokens (quick, brown, fox), got %d: %v", len(tokens), tokens)
	}
}

func TestTokenizeEmpty(t *testing.T) {
	tokens := docindexer.Tokenize("")
	if len(tokens) != 0 {
		t.Errorf("expected empty result, got %v", tokens)
	}
}

func TestTokenizePunctuation(t *testing.T) {
	tokens := docindexer.Tokenize("hello, world! testing...")
	if len(tokens) != 3 {
		t.Fatalf("expected 3 tokens, got %d: %v", len(tokens), tokens)
	}
	if tokens[2] != "testing" {
		t.Errorf("token[2] = %q, want %q", tokens[2], "testing")
	}
}
