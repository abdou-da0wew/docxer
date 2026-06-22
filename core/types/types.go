package types

import (
	"encoding/json"
	"time"
)

type SiteConfig struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	SitemapURL     string `json:"sitemap_url,omitempty"`
	BaseURL        string `json:"base_url,omitempty"`
	DiscoverMethod string `json:"discover_method,omitempty"`
	DiscoverFilter string `json:"discover_filter,omitempty"`
	PagePath       string `json:"page_path,omitempty"`
	URLFilter      string `json:"url_filter,omitempty"`
	Concurrency    int    `json:"concurrency"`
	RequestDelayMs int    `json:"request_delay_ms"`
	MaxDepth       int    `json:"max_depth"`
	CreatedAt      string `json:"created_at"`
	LastCrawledAt  string `json:"last_crawled_at,omitempty"`
	LastIndexedAt  string `json:"last_indexed_at,omitempty"`
	PageCount      int    `json:"page_count"`
	ChunkCount     int    `json:"chunk_count"`
}

type Page struct {
	URL         string    `json:"url"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Content     string    `json:"content"`
	Headings    []Heading `json:"headings"`
	Category    string    `json:"category"`
	Subcategory string    `json:"subcategory"`
	CrawledAt   time.Time `json:"crawled_at"`
	WordCount   int       `json:"word_count"`
}

type Heading struct {
	Level   int    `json:"level"`
	Text    string `json:"text"`
	Content string `json:"content"`
}

type Chunk struct {
	ID       string `json:"id"`
	SiteID   string `json:"site_id"`
	URL      string `json:"url"`
	Title    string `json:"title"`
	Heading  string `json:"heading"`
	Content  string `json:"content"`
	Summary  string `json:"summary"`
	Tokens   int    `json:"tokens"`
	Category string `json:"category"`
}

type SiteIndex struct {
	Version      string              `json:"version"`
	SiteID       string              `json:"site_id"`
	CrawledAt    time.Time           `json:"crawled_at"`
	Pages        int                 `json:"pages"`
	TotalChunks  int                 `json:"total_chunks"`
	TotalWords   int                 `json:"total_words"`
	Categories   []string            `json:"categories"`
	Chunks       []Chunk             `json:"chunks"`
	TFIDF        TFIDFIndex          `json:"tfidf"`
	PageMetadata map[string]PageMeta `json:"page_metadata"`
	Norms        map[string]float64  `json:"norms"`
}

type PageMeta struct {
	URL         string `json:"url"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Subcategory string `json:"subcategory"`
	WordCount   int    `json:"word_count"`
}

type TFIDFIndex struct {
	Vocabulary   map[string]int                `json:"vocabulary"`
	DocFreq      map[string]int                `json:"doc_freq"`
	DocVectors   map[string]map[string]float64 `json:"doc_vectors"`
	NumDocs      int                           `json:"num_docs"`
	AvgDocLength float64                       `json:"avg_doc_length"`
	IDFCache     map[string]float64            `json:"idf_cache"`
}

type SearchQuery struct {
	Text     string `json:"text"`
	SiteID   string `json:"site_id,omitempty"`
	Category string `json:"category,omitempty"`
	Limit    int    `json:"limit,omitempty"`
}

type SearchResult struct {
	SiteID  string  `json:"site_id"`
	ChunkID string  `json:"chunk_id"`
	URL     string  `json:"url"`
	Title   string  `json:"title"`
	Heading string  `json:"heading"`
	Content string  `json:"content"`
	Score   float64 `json:"score"`
}

type SearchResponse struct {
	Results   []SearchResult `json:"results"`
	TotalHits int            `json:"total_hits"`
	TookMs    int64          `json:"took_ms"`
	Query     string         `json:"query"`
}

type EmbeddingRequest struct {
	Input []string `json:"input"`
	Model string   `json:"model"`
}

type EmbeddingResponse struct {
	Data []EmbeddingData `json:"data"`
}

type EmbeddingData struct {
	Embedding []float64 `json:"embedding"`
	Index     int       `json:"index"`
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model            string        `json:"model"`
	Messages         []ChatMessage `json:"messages"`
	Stream           bool          `json:"stream"`
	Temperature      *float64      `json:"temperature,omitempty"`
	TopP             *float64      `json:"top_p,omitempty"`
	MaxTokens        *int          `json:"max_tokens,omitempty"`
	PresencePenalty  *float64      `json:"presence_penalty,omitempty"`
	FrequencyPenalty *float64      `json:"frequency_penalty,omitempty"`
	Stop             []string      `json:"stop,omitempty"`
}

type ChatResponse struct {
	Choices []ChatChoice `json:"choices"`
}

type ChatChoice struct {
	Message ChatMessage `json:"message"`
}

type SiteConfigFile struct {
	Sites []SiteConfig `json:"sites"`
}

type CrawlerConfig struct {
	Concurrency int    `json:"concurrency"`
	DelayMs     int    `json:"delay_ms"`
	TimeoutSec  int    `json:"timeout_sec"`
	UserAgent   string `json:"user_agent"`
}

type Config struct {
	DataDir   string        `json:"data_dir"`
	CacheSize int           `json:"cache_size"`
	AI        AIConfig      `json:"ai"`
	Serve     ServeConfig   `json:"serve"`
	Crawler   CrawlerConfig `json:"crawler"`
}

type AIConfig struct {
	BaseURL          string   `json:"base_url"`
	Model            string   `json:"model"`
	APIKey           string   `json:"api_key"`
	MaxRetries       int      `json:"max_retries"`
	BatchSize        int      `json:"batch_size"`
	Temperature      *float64 `json:"temperature,omitempty"`
	TopP             *float64 `json:"top_p,omitempty"`
	MaxTokens        *int     `json:"max_tokens,omitempty"`
	PresencePenalty  *float64 `json:"presence_penalty,omitempty"`
	FrequencyPenalty *float64 `json:"frequency_penalty,omitempty"`
}

type ServeConfig struct {
	Host              string        `json:"host"`
	Port              int           `json:"port"`
	ReadTimeout       time.Duration `json:"read_timeout"`
	ReadHeaderTimeout time.Duration `json:"read_header_timeout"`
	WriteTimeout      time.Duration `json:"write_timeout"`
	IdleTimeout       time.Duration `json:"idle_timeout"`
}

type GlobalIndexStats struct {
	TotalSites     int            `json:"total_sites"`
	TotalChunks    int            `json:"total_chunks"`
	TotalPages     int            `json:"total_pages"`
	TotalWords     int            `json:"total_words"`
	VocabularySize int            `json:"vocabulary_size"`
	SiteBreakdown  map[string]int `json:"site_breakdown"`
}

type Stats struct {
	Version        string `json:"version"`
	Uptime         string `json:"uptime"`
	TotalSites     int    `json:"total_sites"`
	TotalPages     int    `json:"total_pages"`
	TotalChunks    int    `json:"total_chunks"`
	TotalWords     int    `json:"total_words"`
	MemoryUsageMB  int64  `json:"memory_usage_mb"`
	LoadedSites    int    `json:"loaded_sites"`
	Goroutines     int    `json:"goroutines"`
}

type MCPRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type MCPResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int         `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *MCPError  `json:"error,omitempty"`
}

type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type MCPTool struct {
	Name        string              `json:"name"`
	Description string              `json:"description"`
	InputSchema MCPInputSchema      `json:"inputSchema"`
	Annotations *MCPToolAnnotation  `json:"annotations,omitempty"`
}

type MCPToolAnnotation struct {
	ReadOnlyHint    bool `json:"readOnlyHint"`
	DestructiveHint bool `json:"destructiveHint"`
	IdempotentHint  bool `json:"idempotentHint"`
	OpenWorldHint   bool `json:"openWorldHint"`
}

type MCPInputSchema struct {
	Type       string                  `json:"type"`
	Properties map[string]MCPProperty  `json:"properties"`
	Required   []string                `json:"required,omitempty"`
}

type MCPProperty struct {
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Enum        []string `json:"enum,omitempty"`
	Default     string   `json:"default,omitempty"`
}

type MCPContentItem struct {
	Type    string `json:"type"`
	Text    string `json:"text"`
	IsError bool   `json:"isError,omitempty"`
}

type PageSummary struct {
	URL         string `json:"url"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Subcategory string `json:"subcategory"`
	WordCount   int    `json:"word_count"`
	ChunkCount  int    `json:"chunk_count"`
}

type PaginationResponse struct {
	Total     int  `json:"total"`
	Offset    int  `json:"offset"`
	Limit     int  `json:"limit"`
	HasMore   bool `json:"has_more"`
	NextOffset int `json:"next_offset,omitempty"`
}

type MCPPrompt struct {
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Arguments   []MCPPromptArgument `json:"arguments,omitempty"`
}

type MCPPromptArgument struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

const (
	SearchModeResults     = "results"
	SearchModeSummary     = "summary"
	SearchModeAnswer      = "answer"
	SearchModeConnections = "connections"
	SearchModeUnderstand  = "understand"

	SuggestModeTerms       = "terms"
	SuggestModeRelated     = "related"
	SuggestModeConnections = "connections"

	ResponseFormatMarkdown = "markdown"
	ResponseFormatJSON     = "json"

	CharacterLimit = 25000
)
