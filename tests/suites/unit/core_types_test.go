//go:build unit

package unit

import (
	"encoding/json"
	"testing"
	"time"

	coretypes "github.com/neowspack/docxer/core/types"
)

func TestSiteConfigMarshalRoundTrip(t *testing.T) {
	now := time.Now().Format(time.RFC3339)
	original := coretypes.SiteConfig{
		ID:             "test-site",
		Name:           "Test Site",
		SitemapURL:     "https://example.com/sitemap.xml",
		BaseURL:        "https://example.com",
		DiscoverMethod: "sitemap",
		Concurrency:    4,
		RequestDelayMs: 200,
		MaxDepth:       3,
		PagePath:       "docs",
		CreatedAt:      now,
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.SiteConfig
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.ID != original.ID {
		t.Errorf("ID: got %q, want %q", decoded.ID, original.ID)
	}
	if decoded.Name != original.Name {
		t.Errorf("Name: got %q, want %q", decoded.Name, original.Name)
	}
	if decoded.SitemapURL != original.SitemapURL {
		t.Errorf("SitemapURL: got %q, want %q", decoded.SitemapURL, original.SitemapURL)
	}
	if decoded.BaseURL != original.BaseURL {
		t.Errorf("BaseURL: got %q, want %q", decoded.BaseURL, original.BaseURL)
	}
	if decoded.DiscoverMethod != original.DiscoverMethod {
		t.Errorf("DiscoverMethod: got %q, want %q", decoded.DiscoverMethod, original.DiscoverMethod)
	}
	if decoded.Concurrency != original.Concurrency {
		t.Errorf("Concurrency: got %d, want %d", decoded.Concurrency, original.Concurrency)
	}
	if decoded.RequestDelayMs != original.RequestDelayMs {
		t.Errorf("RequestDelayMs: got %d, want %d", decoded.RequestDelayMs, original.RequestDelayMs)
	}
	if decoded.MaxDepth != original.MaxDepth {
		t.Errorf("MaxDepth: got %d, want %d", decoded.MaxDepth, original.MaxDepth)
	}
	if decoded.PagePath != original.PagePath {
		t.Errorf("PagePath: got %q, want %q", decoded.PagePath, original.PagePath)
	}
	if decoded.CreatedAt != original.CreatedAt {
		t.Errorf("CreatedAt: got %q, want %q", decoded.CreatedAt, original.CreatedAt)
	}
}

func TestSiteConfigZeroValues(t *testing.T) {
	original := coretypes.SiteConfig{}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal zero value failed: %v", err)
	}
	var decoded coretypes.SiteConfig
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal zero value failed: %v", err)
	}
}

func TestChunkRoundTrip(t *testing.T) {
	original := coretypes.Chunk{
		ID:       "chunk-1",
		SiteID:   "test-site",
		URL:      "https://example.com/page",
		Title:    "Test Page",
		Heading:  "# Introduction",
		Content:  "This is test content with enough words to be meaningful for testing round-trip serialization across JSON boundaries and back again.",
		Summary:  "A test chunk",
		Tokens:   20,
		Category: "getting-started",
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.Chunk
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.ID != original.ID {
		t.Errorf("ID: got %q, want %q", decoded.ID, original.ID)
	}
	if decoded.SiteID != original.SiteID {
		t.Errorf("SiteID: got %q, want %q", decoded.SiteID, original.SiteID)
	}
	if decoded.URL != original.URL {
		t.Errorf("URL: got %q, want %q", decoded.URL, original.URL)
	}
	if decoded.Title != original.Title {
		t.Errorf("Title: got %q, want %q", decoded.Title, original.Title)
	}
	if decoded.Heading != original.Heading {
		t.Errorf("Heading: got %q, want %q", decoded.Heading, original.Heading)
	}
	if decoded.Content != original.Content {
		t.Errorf("Content: got %q, want %q", decoded.Content, original.Content)
	}
	if decoded.Summary != original.Summary {
		t.Errorf("Summary: got %q, want %q", decoded.Summary, original.Summary)
	}
	if decoded.Tokens != original.Tokens {
		t.Errorf("Tokens: got %d, want %d", decoded.Tokens, original.Tokens)
	}
	if decoded.Category != original.Category {
		t.Errorf("Category: got %q, want %q", decoded.Category, original.Category)
	}
}

func TestChunkEmptyStringFields(t *testing.T) {
	original := coretypes.Chunk{
		ID:      "chunk-1",
		SiteID:  "test",
		URL:     "https://example.com",
		Title:   "",
		Heading: "",
		Content: "",
		Tokens:  0,
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.Chunk
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.Title != "" {
		t.Errorf("expected empty Title, got %q", decoded.Title)
	}
}

func TestSiteIndexRoundTrip(t *testing.T) {
	original := coretypes.SiteIndex{
		Version:     "1",
		SiteID:      "test",
		TotalChunks: 5,
		TotalWords:  1000,
		Categories:  []string{"guide", "reference"},
		Chunks: []coretypes.Chunk{
			{ID: "c1", SiteID: "test", URL: "https://example.com/1", Content: "chunk one"},
			{ID: "c2", SiteID: "test", URL: "https://example.com/2", Content: "chunk two"},
		},
		TFIDF: coretypes.TFIDFIndex{
			Vocabulary:    map[string]int{"hello": 1, "world": 1},
			DocFreq:       map[string]int{"hello": 1, "world": 2},
			NumDocs:       2,
			AvgDocLength:  5.5,
		},
		PageMetadata: map[string]coretypes.PageMeta{
			"https://example.com/1": {URL: "https://example.com/1", Title: "Page 1", WordCount: 100},
		},
		Norms: map[string]float64{
			"https://example.com/1": 1.5,
		},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.SiteIndex
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.Version != original.Version {
		t.Errorf("Version: got %q, want %q", decoded.Version, original.Version)
	}
	if decoded.TotalChunks != original.TotalChunks {
		t.Errorf("TotalChunks: got %d, want %d", decoded.TotalChunks, original.TotalChunks)
	}
	if len(decoded.Chunks) != len(original.Chunks) {
		t.Errorf("Chunks length: got %d, want %d", len(decoded.Chunks), len(original.Chunks))
	}
	if decoded.TFIDF.NumDocs != original.TFIDF.NumDocs {
		t.Errorf("TFIDF.NumDocs: got %d, want %d", decoded.TFIDF.NumDocs, original.TFIDF.NumDocs)
	}
}

func TestSiteIndexNilMaps(t *testing.T) {
	original := coretypes.SiteIndex{
		Version: "1",
		SiteID:  "test",
		TFIDF:   coretypes.TFIDFIndex{},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.SiteIndex
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
}

func TestTFIDFIndexRoundTrip(t *testing.T) {
	original := coretypes.TFIDFIndex{
		Vocabulary:    map[string]int{"a": 1, "b": 2, "c": 3},
		DocFreq:       map[string]int{"a": 2, "b": 1, "c": 3},
		DocVectors:    map[string]map[string]float64{"0": {"a": 0.5, "b": 0.3}, "1": {"c": 0.8}},
		NumDocs:       2,
		AvgDocLength:  7.5,
		IDFCache:      map[string]float64{"a": 0.5, "b": 1.0, "c": 0.2},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.TFIDFIndex
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.NumDocs != original.NumDocs {
		t.Errorf("NumDocs: got %d, want %d", decoded.NumDocs, original.NumDocs)
	}
	if len(decoded.Vocabulary) != len(original.Vocabulary) {
		t.Errorf("Vocabulary size: got %d, want %d", len(decoded.Vocabulary), len(original.Vocabulary))
	}
	if len(decoded.DocVectors) != len(original.DocVectors) {
		t.Errorf("DocVectors size: got %d, want %d", len(decoded.DocVectors), len(original.DocVectors))
	}
}

func TestTFIDFIndexEmpty(t *testing.T) {
	original := coretypes.TFIDFIndex{}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal empty TFIDFIndex failed: %v", err)
	}
	var decoded coretypes.TFIDFIndex
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal empty TFIDFIndex failed: %v", err)
	}
}

func TestSearchResultAllFields(t *testing.T) {
	original := coretypes.SearchResult{
		SiteID:  "test",
		ChunkID: "chunk-1",
		URL:     "https://example.com/page",
		Title:   "Test Page",
		Heading: "# Intro",
		Content: "Content here",
		Score:   0.85,
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.SearchResult
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.SiteID != original.SiteID {
		t.Errorf("SiteID: got %q, want %q", decoded.SiteID, original.SiteID)
	}
	if decoded.ChunkID != original.ChunkID {
		t.Errorf("ChunkID: got %q, want %q", decoded.ChunkID, original.ChunkID)
	}
	if decoded.Score != original.Score {
		t.Errorf("Score: got %f, want %f", decoded.Score, original.Score)
	}
}

func TestSearchResultZeroScore(t *testing.T) {
	original := coretypes.SearchResult{
		SiteID:  "test",
		ChunkID: "c1",
		URL:     "https://example.com",
		Title:   "Page",
		Content: "Content",
		Score:   0.0,
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.SearchResult
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.Score != 0.0 {
		t.Errorf("Score: got %f, want 0.0", decoded.Score)
	}
}

func TestChatRequestTemperature(t *testing.T) {
	req := &coretypes.ChatRequest{
		Model:    "test-model",
		Messages: []coretypes.ChatMessage{{Role: "user", Content: "hello"}},
	}
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if containsJSONKey(data, "temperature") {
		t.Error("temperature should be omitted when nil")
	}
	temp := 0.5
	req.Temperature = &temp
	data, err = json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal with temp failed: %v", err)
	}
	if !containsJSONKey(data, "temperature") {
		t.Error("temperature should be present when set")
	}
}

func containsJSONKey(data []byte, key string) bool {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(data, &m); err != nil {
		return false
	}
	_, ok := m[key]
	return ok
}

func TestChatRequestAllFields(t *testing.T) {
	temp := 0.7
	topP := 0.9
	maxTok := 100
	presPen := 0.1
	freqPen := 0.2
	stop := []string{"\n"}
	req := &coretypes.ChatRequest{
		Model:             "test-model",
		Messages:          []coretypes.ChatMessage{{Role: "user", Content: "hello"}},
		Temperature:       &temp,
		TopP:              &topP,
		MaxTokens:         &maxTok,
		PresencePenalty:   &presPen,
		FrequencyPenalty:  &freqPen,
		Stop:              stop,
	}
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if !containsJSONKey(data, "temperature") {
		t.Error("temperature should be present")
	}
	if !containsJSONKey(data, "top_p") {
		t.Error("top_p should be present")
	}
	if !containsJSONKey(data, "max_tokens") {
		t.Error("max_tokens should be present")
	}
	var decoded coretypes.ChatRequest
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.Model != req.Model {
		t.Errorf("Model: got %q, want %q", decoded.Model, req.Model)
	}
}

func TestChatRequestEmptyMessages(t *testing.T) {
	req := &coretypes.ChatRequest{
		Model:    "test-model",
		Messages: []coretypes.ChatMessage{},
	}
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.ChatRequest
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if len(decoded.Messages) != 0 {
		t.Errorf("Messages: got %d, want 0", len(decoded.Messages))
	}
}

func TestMCPToolAnnotations(t *testing.T) {
	ann := coretypes.MCPToolAnnotation{
		ReadOnlyHint:      true,
		DestructiveHint:   false,
		IdempotentHint:    true,
		OpenWorldHint:     false,
	}
	data, err := json.Marshal(ann)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.MCPToolAnnotation
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if !decoded.ReadOnlyHint {
		t.Error("ReadOnlyHint should be true")
	}
	if decoded.DestructiveHint {
		t.Error("DestructiveHint should be false")
	}
}

func TestMCPPropertyDefault(t *testing.T) {
	prop := coretypes.MCPProperty{
		Type:        "string",
		Description: "A test property",
		Default:     "default-value",
	}
	data, err := json.Marshal(prop)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.MCPProperty
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.Default != "default-value" {
		t.Errorf("Default: got %q, want %q", decoded.Default, "default-value")
	}
}

func TestMCPContentItemIsError(t *testing.T) {
	item := coretypes.MCPContentItem{
		Type:    "text",
		Text:    "error occurred",
		IsError: true,
	}
	data, err := json.Marshal(item)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if !containsJSONKey(data, "isError") {
		t.Error("isError should be present when true")
	}
	item.IsError = false
	data, err = json.Marshal(item)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if containsJSONKey(data, "isError") {
		t.Error("isError should be omitted when false")
	}
}

func TestPaginationResponseHasMore(t *testing.T) {
	resp := coretypes.PaginationResponse{
		Total:      100,
		Offset:     0,
		Limit:      10,
		HasMore:    true,
		NextOffset: 10,
	}
	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.PaginationResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if !decoded.HasMore {
		t.Error("HasMore should be true")
	}
	if decoded.NextOffset != 10 {
		t.Errorf("NextOffset: got %d, want 10", decoded.NextOffset)
	}
}

func TestConfigDefaults(t *testing.T) {
	cfg := coretypes.Config{}
	if cfg.DataDir != "" {
		t.Errorf("DataDir: got %q, want empty", cfg.DataDir)
	}
	if cfg.CacheSize != 0 {
		t.Errorf("CacheSize: got %d, want 0", cfg.CacheSize)
	}
}

func TestAIConfigOptionalFields(t *testing.T) {
	jsonStr := `{"base_url":"https://api.example.com","model":"test-model","api_key":"key"}`
	var cfg coretypes.AIConfig
	if err := json.Unmarshal([]byte(jsonStr), &cfg); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if cfg.Temperature != nil {
		t.Error("Temperature should be nil when not set")
	}
	if cfg.MaxTokens != nil {
		t.Error("MaxTokens should be nil when not set")
	}
}

func TestServeConfig(t *testing.T) {
	original := coretypes.ServeConfig{Host: "0.0.0.0", Port: 8080}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.ServeConfig
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.Host != original.Host {
		t.Errorf("Host: got %q, want %q", decoded.Host, original.Host)
	}
	if decoded.Port != original.Port {
		t.Errorf("Port: got %d, want %d", decoded.Port, original.Port)
	}
}

func TestStatsAllFields(t *testing.T) {
	original := coretypes.Stats{
		Version:       "1.0",
		Uptime:        "3600",
		TotalSites:    5,
		TotalPages:    100,
		TotalChunks:   500,
		TotalWords:    50000,
		MemoryUsageMB: 25,
		LoadedSites:   3,
		Goroutines:    12,
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.Stats
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.TotalSites != original.TotalSites {
		t.Errorf("TotalSites: got %d, want %d", decoded.TotalSites, original.TotalSites)
	}
	if decoded.TotalChunks != original.TotalChunks {
		t.Errorf("TotalChunks: got %d, want %d", decoded.TotalChunks, original.TotalChunks)
	}
}

func TestConstants(t *testing.T) {
	if coretypes.SearchModeResults != "results" {
		t.Errorf("SearchModeResults: got %q, want %q", coretypes.SearchModeResults, "results")
	}
	if coretypes.SearchModeSummary != "summary" {
		t.Errorf("SearchModeSummary: got %q, want %q", coretypes.SearchModeSummary, "summary")
	}
	if coretypes.SearchModeAnswer != "answer" {
		t.Errorf("SearchModeAnswer: got %q, want %q", coretypes.SearchModeAnswer, "answer")
	}
	if coretypes.SearchModeConnections != "connections" {
		t.Errorf("SearchModeConnections: got %q, want %q", coretypes.SearchModeConnections, "connections")
	}
	if coretypes.SearchModeUnderstand != "understand" {
		t.Errorf("SearchModeUnderstand: got %q, want %q", coretypes.SearchModeUnderstand, "understand")
	}
	if coretypes.ResponseFormatMarkdown != "markdown" {
		t.Errorf("ResponseFormatMarkdown: got %q, want %q", coretypes.ResponseFormatMarkdown, "markdown")
	}
	if coretypes.ResponseFormatJSON != "json" {
		t.Errorf("ResponseFormatJSON: got %q, want %q", coretypes.ResponseFormatJSON, "json")
	}
	if coretypes.CharacterLimit != 25000 {
		t.Errorf("CharacterLimit: got %d, want %d", coretypes.CharacterLimit, 25000)
	}
}

func TestGlobalIndexStats(t *testing.T) {
	original := coretypes.GlobalIndexStats{
		TotalSites:     3,
		TotalChunks:    500,
		TotalPages:     100,
		TotalWords:     50000,
		VocabularySize: 2000,
		SiteBreakdown: map[string]int{
			"site-a": 200,
			"site-b": 150,
			"site-c": 150,
		},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.GlobalIndexStats
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.TotalSites != original.TotalSites {
		t.Errorf("TotalSites: got %d, want %d", decoded.TotalSites, original.TotalSites)
	}
	if len(decoded.SiteBreakdown) != len(original.SiteBreakdown) {
		t.Errorf("SiteBreakdown length: got %d, want %d", len(decoded.SiteBreakdown), len(original.SiteBreakdown))
	}
}

func TestEmbeddingTypes(t *testing.T) {
	req := coretypes.EmbeddingRequest{
		Input: []string{"hello world"},
		Model: "test-model",
	}
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal embedding request failed: %v", err)
	}
	var decodedReq coretypes.EmbeddingRequest
	if err := json.Unmarshal(data, &decodedReq); err != nil {
		t.Fatalf("unmarshal embedding request failed: %v", err)
	}
	if decodedReq.Model != req.Model {
		t.Errorf("Model: got %q, want %q", decodedReq.Model, req.Model)
	}
	resp := coretypes.EmbeddingResponse{
		Data: []coretypes.EmbeddingData{
			{Embedding: []float64{0.1, 0.2, 0.3}, Index: 0},
		},
	}
	data, err = json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal embedding response failed: %v", err)
	}
	var decodedResp coretypes.EmbeddingResponse
	if err := json.Unmarshal(data, &decodedResp); err != nil {
		t.Fatalf("unmarshal embedding response failed: %v", err)
	}
	if len(decodedResp.Data) != 1 {
		t.Errorf("Data length: got %d, want 1", len(decodedResp.Data))
	}
}

func TestMCPRequestResponse(t *testing.T) {
	req := coretypes.MCPRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/list",
	}
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal MCPRequest failed: %v", err)
	}
	var decodedReq coretypes.MCPRequest
	if err := json.Unmarshal(data, &decodedReq); err != nil {
		t.Fatalf("unmarshal MCPRequest failed: %v", err)
	}
	if decodedReq.Method != req.Method {
		t.Errorf("Method: got %q, want %q", decodedReq.Method, req.Method)
	}
	resp := coretypes.MCPResponse{
		JSONRPC: "2.0",
		ID:      1,
		Result:  map[string]interface{}{"tools": []interface{}{}},
	}
	data, err = json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal MCPResponse failed: %v", err)
	}
	var decodedResp coretypes.MCPResponse
	if err := json.Unmarshal(data, &decodedResp); err != nil {
		t.Fatalf("unmarshal MCPResponse failed: %v", err)
	}
	if decodedResp.ID != resp.ID {
		t.Errorf("ID: got %d, want %d", decodedResp.ID, resp.ID)
	}
}

func TestPageRoundTrip(t *testing.T) {
	original := coretypes.Page{
		URL:         "https://example.com/page",
		Title:       "Test Page",
		Description: "A test page description",
		Content:     "Page content here",
		Headings:    []coretypes.Heading{{Level: 1, Text: "Intro", Content: "Introduction content"}},
		Category:    "docs",
		Subcategory: "guide",
		WordCount:   150,
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.Page
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.URL != original.URL {
		t.Errorf("URL: got %q, want %q", decoded.URL, original.URL)
	}
	if decoded.Title != original.Title {
		t.Errorf("Title: got %q, want %q", decoded.Title, original.Title)
	}
	if len(decoded.Headings) != 1 {
		t.Errorf("Headings length: got %d, want 1", len(decoded.Headings))
	}
}

func TestSearchResponseAllFields(t *testing.T) {
	original := coretypes.SearchResponse{
		Results: []coretypes.SearchResult{
			{SiteID: "test", ChunkID: "c1", URL: "https://example.com/1", Title: "Page 1", Content: "content", Score: 0.9},
		},
		TotalHits: 1,
		TookMs:    42,
		Query:     "test query",
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.SearchResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.TotalHits != original.TotalHits {
		t.Errorf("TotalHits: got %d, want %d", decoded.TotalHits, original.TotalHits)
	}
	if decoded.Query != original.Query {
		t.Errorf("Query: got %q, want %q", decoded.Query, original.Query)
	}
}

func TestSiteConfigFileRoundTrip(t *testing.T) {
	original := coretypes.SiteConfigFile{
		Sites: []coretypes.SiteConfig{
			{ID: "site-1", Name: "Site 1", BaseURL: "https://example.com"},
			{ID: "site-2", Name: "Site 2", BaseURL: "https://example.org"},
		},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.SiteConfigFile
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if len(decoded.Sites) != 2 {
		t.Errorf("Sites length: got %d, want 2", len(decoded.Sites))
	}
}

func TestSearchQuery(t *testing.T) {
	original := coretypes.SearchQuery{
		Text:     "what is docxer",
		SiteID:   "test-site",
		Category: "docs",
		Limit:    10,
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.SearchQuery
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.Text != original.Text {
		t.Errorf("Text: got %q, want %q", decoded.Text, original.Text)
	}
	if decoded.Limit != original.Limit {
		t.Errorf("Limit: got %d, want %d", decoded.Limit, original.Limit)
	}
}

func TestChatResponse(t *testing.T) {
	original := coretypes.ChatResponse{
		Choices: []coretypes.ChatChoice{
			{Message: coretypes.ChatMessage{Role: "assistant", Content: "Hello!"}},
		},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.ChatResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if len(decoded.Choices) != 1 {
		t.Errorf("Choices length: got %d, want 1", len(decoded.Choices))
	}
	if decoded.Choices[0].Message.Role != "assistant" {
		t.Errorf("Role: got %q, want %q", decoded.Choices[0].Message.Role, "assistant")
	}
}

func TestMCPToolRoundTrip(t *testing.T) {
	original := coretypes.MCPTool{
		Name:        "test_tool",
		Description: "A test tool",
		InputSchema: coretypes.MCPInputSchema{
			Type:       "object",
			Properties: map[string]coretypes.MCPProperty{"arg1": {Type: "string", Description: "An argument"}},
			Required:   []string{"arg1"},
		},
		Annotations: &coretypes.MCPToolAnnotation{ReadOnlyHint: true, IdempotentHint: true},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.MCPTool
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.Name != original.Name {
		t.Errorf("Name: got %q, want %q", decoded.Name, original.Name)
	}
	if decoded.Annotations == nil || !decoded.Annotations.ReadOnlyHint {
		t.Error("ReadOnlyHint should be true in annotations")
	}
}

func TestMCPError(t *testing.T) {
	original := coretypes.MCPError{Code: -32601, Message: "Method not found"}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.MCPError
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.Code != original.Code {
		t.Errorf("Code: got %d, want %d", decoded.Code, original.Code)
	}
}

func TestPageMetaRoundTrip(t *testing.T) {
	original := coretypes.PageMeta{
		URL:         "https://example.com/page",
		Title:       "Test",
		Category:    "docs",
		Subcategory: "guide",
		WordCount:   200,
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.PageMeta
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.URL != original.URL {
		t.Errorf("URL: got %q, want %q", decoded.URL, original.URL)
	}
}

func TestPageSummaryRoundTrip(t *testing.T) {
	original := coretypes.PageSummary{
		URL:         "https://example.com/page",
		Title:       "Test",
		Category:    "docs",
		Subcategory: "guide",
		WordCount:   200,
		ChunkCount:  5,
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.PageSummary
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.ChunkCount != original.ChunkCount {
		t.Errorf("ChunkCount: got %d, want %d", decoded.ChunkCount, original.ChunkCount)
	}
}

func TestMCPPromptRoundTrip(t *testing.T) {
	original := coretypes.MCPPrompt{
		Name:        "summarize",
		Description: "Summarize content",
		Arguments: []coretypes.MCPPromptArgument{
			{Name: "text", Description: "Text to summarize", Required: true},
		},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded coretypes.MCPPrompt
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.Name != original.Name {
		t.Errorf("Name: got %q, want %q", decoded.Name, original.Name)
	}
	if len(decoded.Arguments) != 1 {
		t.Errorf("Arguments length: got %d, want 1", len(decoded.Arguments))
	}
}
