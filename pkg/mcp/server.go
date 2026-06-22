package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/neowspack/docxer/pkg/ai"
	"github.com/neowspack/docxer/pkg/crawler"
	"github.com/neowspack/docxer/pkg/extract"
	"github.com/neowspack/docxer/pkg/registry"
	"github.com/neowspack/docxer/pkg/types"
)

const defaultRequestTimeout = 30 * time.Second
const mcpVersion = "2.0"

type Server struct {
	reg            *registry.Registry
	ai             *ai.Client
	logger         *log.Logger
	scanner        *bufio.Scanner
	shutdownCtx    context.Context
	requestTimeout time.Duration
}

func New(reg *registry.Registry, aiClient *ai.Client, shutdownCtx context.Context) *Server {
	return &Server{
		reg:            reg,
		ai:             aiClient,
		logger:         log.New(os.Stderr, "[mcp] ", log.Ltime),
		scanner:        bufio.NewScanner(os.Stdin),
		shutdownCtx:    shutdownCtx,
		requestTimeout: defaultRequestTimeout,
	}
}

func (s *Server) Run() error {
	s.logger.Printf("MCP server starting")

	type lineResult struct {
		line string
		err  error
	}
	lineCh := make(chan lineResult, 1)

	go func() {
		for s.scanner.Scan() {
			lineCh <- lineResult{line: s.scanner.Text()}
		}
		if err := s.scanner.Err(); err != nil {
			lineCh <- lineResult{err: fmt.Errorf("scanner error: %w", err)}
		}
		close(lineCh)
	}()

	for {
		select {
		case <-s.shutdownCtx.Done():
			s.logger.Printf("shutdown requested — stopping MCP server")
			return nil
		case res, ok := <-lineCh:
			if !ok {
				return nil
			}
			if res.err != nil {
				return res.err
			}
			line := res.line
			if strings.TrimSpace(line) == "" {
				continue
			}

			var req types.MCPRequest
			if err := json.Unmarshal([]byte(line), &req); err != nil {
				s.logger.Printf("parse error: %v", err)
				s.writeResponse(types.MCPResponse{
					JSONRPC: mcpVersion,
					ID:      -1,
					Error: &types.MCPError{
						Code:    -32700,
						Message: "Parse error: " + err.Error(),
					},
				})
				continue
			}

			if req.Method == "" || strings.HasPrefix(req.Method, "notifications/") {
				continue
			}

			resp := s.handleRequest(req)
			s.writeResponse(resp)
		}
	}
}

func (s *Server) writeResponse(resp types.MCPResponse) {
	data, err := json.Marshal(resp)
	if err != nil {
		s.logger.Printf("marshal response error: %v", err)
		return
	}
	fmt.Println(string(data))
}

func errorResponse(id int, code int, message string) types.MCPResponse {
	return types.MCPResponse{
		JSONRPC: mcpVersion,
		ID:      id,
		Error:   &types.MCPError{Code: code, Message: message},
	}
}

func successResponse(id int, result interface{}) types.MCPResponse {
	return types.MCPResponse{
		JSONRPC: mcpVersion,
		ID:      id,
		Result:  result,
	}
}

func toolSuccess(id int, text string, extra map[string]interface{}) types.MCPResponse {
	result := map[string]interface{}{
		"content": []types.MCPContentItem{
			{Type: "text", Text: text},
		},
	}
	for k, v := range extra {
		result[k] = v
	}
	return types.MCPResponse{
		JSONRPC: mcpVersion,
		ID:      id,
		Result:  result,
	}
}

func toolError(id int, message string) types.MCPResponse {
	return types.MCPResponse{
		JSONRPC: mcpVersion,
		ID:      id,
		Result: map[string]interface{}{
			"content": []types.MCPContentItem{
				{Type: "text", Text: message, IsError: true},
			},
		},
	}
}

func mustMarshalJSON(v interface{}) string {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprintf(`{"error": "marshal failed: %s"}`, err.Error())
	}
	return string(data)
}

func truncateContent(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}

func enforceCharLimit(text string) string {
	runes := []rune(text)
	if len(runes) <= types.CharacterLimit {
		return text
	}
	return string(runes[:types.CharacterLimit]) +
		"\n\n[Response truncated at 25000 characters. Refine your query for more specific results.]"
}

func isJSON(fmt string) bool {
	return fmt == "json"
}

func (s *Server) handleRequest(req types.MCPRequest) types.MCPResponse {
	start := time.Now()
	defer func() {
		if req.Method == "tools/call" {
			s.logger.Printf("request: method=%s duration=%v", req.Method, time.Since(start))
		}
	}()

	switch req.Method {
	case "initialize":
		return s.handleInitialize(req)
	case "ping":
		return successResponse(req.ID, map[string]interface{}{})
	case "tools/list":
		return s.handleToolsList(req)
	case "tools/call":
		return s.handleToolsCall(req)
	case "resources/list":
		return s.handleResourcesList(req)
	case "resources/read":
		return s.handleResourcesRead(req)
	case "prompts/list":
		return s.handlePromptsList(req)
	case "prompts/get":
		return s.handlePromptsGet(req)
	default:
		return errorResponse(req.ID, -32601, "Method not found: "+req.Method)
	}
}

func (s *Server) handleInitialize(req types.MCPRequest) types.MCPResponse {
	return successResponse(req.ID, map[string]interface{}{
		"protocolVersion": "2024-11-05",
		"capabilities": map[string]interface{}{
			"tools":     map[string]interface{}{},
			"resources": map[string]interface{}{},
			"prompts":   map[string]interface{}{},
		},
		"serverInfo": map[string]string{
			"name":    "neowspack-docs-mcp",
			"version": "2.0.0",
		},
	})
}

func annReadOnly() *types.MCPToolAnnotation {
	return &types.MCPToolAnnotation{ReadOnlyHint: true, IdempotentHint: true}
}

func annDestructive() *types.MCPToolAnnotation {
	return &types.MCPToolAnnotation{DestructiveHint: true}
}

func annRemove() *types.MCPToolAnnotation {
	return &types.MCPToolAnnotation{DestructiveHint: true, IdempotentHint: true}
}

func (s *Server) handleToolsList(req types.MCPRequest) types.MCPResponse {
	return successResponse(req.ID, map[string]interface{}{
		"tools": s.availableTools(),
	})
}

func (s *Server) availableTools() []types.MCPTool {
	str := func(s string) string { return s }
	return []types.MCPTool{
		{
			Name:        "docs_search",
			Description: "Search documentation across indexed sites. Supports multiple modes: results (ranked chunks), summary (AI synthesis), answer (AI answer), connections (cross-topic), understand (deep explanation). Content is truncated to 200 chars in results mode.",
			InputSchema: types.MCPInputSchema{
				Type: "object",
				Properties: map[string]types.MCPProperty{
					"text":            {Type: "string", Description: "Search query text (required)"},
					"site_id":         {Type: "string", Description: "Optional site ID to scope search to a single site"},
					"category":        {Type: "string", Description: "Optional category filter"},
					"limit":           {Type: "number", Description: "Maximum number of results (1-50, default 10)"},
					"offset":          {Type: "number", Description: "Pagination offset (default 0)"},
					"mode":            {Type: "string", Description: "Search mode: results, summary, answer, connections, understand", Enum: []string{"results", "summary", "answer", "connections", "understand"}, Default: str(types.SearchModeResults)},
					"response_format": {Type: "string", Description: "Output format: markdown or json", Enum: []string{types.ResponseFormatMarkdown, types.ResponseFormatJSON}, Default: str(types.ResponseFormatMarkdown)},
				},
				Required: []string{"text"},
			},
			Annotations: annReadOnly(),
		},
		{
			Name:        "docs_get_page",
			Description: "Get page metadata and chunk headings for a URL. Returns title, category, word count, and a list of chunk headings (no full content). Use docs_get_chunk to retrieve specific chunk content.",
			InputSchema: types.MCPInputSchema{
				Type: "object",
				Properties: map[string]types.MCPProperty{
					"url":             {Type: "string", Description: "Page URL to look up (required)"},
					"site_id":         {Type: "string", Description: "Optional site ID to scope the search"},
					"response_format": {Type: "string", Description: "Output format: markdown or json", Enum: []string{types.ResponseFormatMarkdown, types.ResponseFormatJSON}, Default: str(types.ResponseFormatMarkdown)},
				},
				Required: []string{"url"},
			},
			Annotations: annReadOnly(),
		},
		{
			Name:        "docs_get_chunk",
			Description: "Get a single chunk by ID with full content. Searches all indexed sites for the chunk ID. This is the drill-down tool for reading full documentation content.",
			InputSchema: types.MCPInputSchema{
				Type: "object",
				Properties: map[string]types.MCPProperty{
					"chunk_id":        {Type: "string", Description: "Chunk ID to retrieve (required)"},
					"site_id":         {Type: "string", Description: "Optional site ID to scope the search"},
					"response_format": {Type: "string", Description: "Output format: markdown or json", Enum: []string{types.ResponseFormatMarkdown, types.ResponseFormatJSON}, Default: str(types.ResponseFormatMarkdown)},
				},
				Required: []string{"chunk_id"},
			},
			Annotations: annReadOnly(),
		},
		{
			Name:        "docs_list_sites",
			Description: "List all configured documentation sites with their configs (name, id, pages, chunks, last indexed time).",
			InputSchema: types.MCPInputSchema{
				Type: "object",
				Properties: map[string]types.MCPProperty{
					"response_format": {Type: "string", Description: "Output format: markdown or json", Enum: []string{types.ResponseFormatMarkdown, types.ResponseFormatJSON}, Default: str(types.ResponseFormatMarkdown)},
				},
			},
			Annotations: annReadOnly(),
		},
		{
			Name:        "docs_get_site",
			Description: "Get full configuration details for a specific documentation site.",
			InputSchema: types.MCPInputSchema{
				Type: "object",
				Properties: map[string]types.MCPProperty{
					"site_id":         {Type: "string", Description: "Site ID (required)"},
					"response_format": {Type: "string", Description: "Output format: markdown or json", Enum: []string{types.ResponseFormatMarkdown, types.ResponseFormatJSON}, Default: str(types.ResponseFormatMarkdown)},
				},
				Required: []string{"site_id"},
			},
			Annotations: annReadOnly(),
		},
		{
			Name:        "docs_list_pages",
			Description: "List pages for a site with pagination. Returns page metadata (title, url, category, word_count, chunk_count) without content.",
			InputSchema: types.MCPInputSchema{
				Type: "object",
				Properties: map[string]types.MCPProperty{
					"site_id":         {Type: "string", Description: "Site ID (required)"},
					"limit":           {Type: "number", Description: "Maximum number of pages (1-100, default 20)"},
					"offset":          {Type: "number", Description: "Pagination offset (default 0)"},
					"response_format": {Type: "string", Description: "Output format: markdown or json", Enum: []string{types.ResponseFormatMarkdown, types.ResponseFormatJSON}, Default: str(types.ResponseFormatMarkdown)},
				},
				Required: []string{"site_id"},
			},
			Annotations: annReadOnly(),
		},
		{
			Name:        "docs_list_categories",
			Description: "List all categories for a specific indexed site, with chunk counts per category.",
			InputSchema: types.MCPInputSchema{
				Type: "object",
				Properties: map[string]types.MCPProperty{
					"site_id":         {Type: "string", Description: "Site ID (required)"},
					"response_format": {Type: "string", Description: "Output format: markdown or json", Enum: []string{types.ResponseFormatMarkdown, types.ResponseFormatJSON}, Default: str(types.ResponseFormatMarkdown)},
				},
				Required: []string{"site_id"},
			},
			Annotations: annReadOnly(),
		},
		{
			Name:        "docs_add_site",
			Description: "Register a new documentation site for crawling and indexing. Returns the site config with generated ID.",
			InputSchema: types.MCPInputSchema{
				Type: "object",
				Properties: map[string]types.MCPProperty{
					"name":            {Type: "string", Description: "Human-readable name for the site (required)"},
					"sitemap_url":     {Type: "string", Description: "URL to the site's sitemap.xml (optional if discover_method is set)"},
					"base_url":        {Type: "string", Description: "Base URL for non-sitemap discovery"},
					"discover_method": {Type: "string", Description: "URL discovery method: sitemap (default), mediawiki, or github_wiki"},
					"discover_filter": {Type: "string", Description: "Optional filter for mediawiki: 'category:Name' for category members"},
					"page_path":       {Type: "string", Description: "Page URL path prefix, default /w/. Use /wiki/ for some MediaWiki sites"},
					"url_filter":      {Type: "string", Description: "Regex pattern to filter discovered URLs"},
				},
				Required: []string{"name"},
			},
			Annotations: annDestructive(),
		},
		{
			Name:        "docs_remove_site",
			Description: "Remove a site and all its indexed data from the system. This operation is idempotent — removing a site that doesn't exist returns success.",
			InputSchema: types.MCPInputSchema{
				Type: "object",
				Properties: map[string]types.MCPProperty{
					"site_id": {Type: "string", Description: "Site ID to remove (required)"},
				},
				Required: []string{"site_id"},
			},
			Annotations: annRemove(),
		},
		{
			Name:        "docs_crawl_site",
			Description: "Trigger a full crawl and re-index of a site. Returns immediately; the crawl runs in the background. Check site config last_indexed_at to see when it completes.",
			InputSchema: types.MCPInputSchema{
				Type: "object",
				Properties: map[string]types.MCPProperty{
					"site_id": {Type: "string", Description: "Site ID to crawl (required)"},
				},
				Required: []string{"site_id"},
			},
			Annotations: annDestructive(),
		},
		{
			Name:        "docs_stats",
			Description: "Get overall server and index statistics: version, uptime, total sites/pages/chunks/words, loaded sites.",
			InputSchema: types.MCPInputSchema{
				Type: "object",
				Properties: map[string]types.MCPProperty{
					"response_format": {Type: "string", Description: "Output format: markdown or json", Enum: []string{types.ResponseFormatMarkdown, types.ResponseFormatJSON}, Default: str(types.ResponseFormatMarkdown)},
				},
			},
			Annotations: annReadOnly(),
		},
		{
			Name:        "docs_suggest",
			Description: "Suggest search terms or find related topics from the index. Modes: terms (vocabulary suggestions), related (extract common terms from search results), connections (group results by site). Lightweight — no AI needed.",
			InputSchema: types.MCPInputSchema{
				Type: "object",
				Properties: map[string]types.MCPProperty{
					"text":            {Type: "string", Description: "Input text to base suggestions on (required)"},
					"mode":            {Type: "string", Description: "Suggest mode: terms, related, connections", Enum: []string{types.SuggestModeTerms, types.SuggestModeRelated, types.SuggestModeConnections}, Default: str(types.SuggestModeTerms)},
					"site_id":         {Type: "string", Description: "Optional site ID to scope suggestions"},
					"limit":           {Type: "number", Description: "Maximum number of suggestions (1-20, default 10)"},
					"response_format": {Type: "string", Description: "Output format: markdown or json", Enum: []string{types.ResponseFormatMarkdown, types.ResponseFormatJSON}, Default: str(types.ResponseFormatMarkdown)},
				},
				Required: []string{"text"},
			},
			Annotations: annReadOnly(),
		},
		{
			Name:        "docs_connect",
			Description: "Connect two topics across documentation. Searches for both topics and explains their relationship. Uses AI if available for synthesis, otherwise shows a side-by-side comparison.",
			InputSchema: types.MCPInputSchema{
				Type: "object",
				Properties: map[string]types.MCPProperty{
					"topic_a":         {Type: "string", Description: "First topic (required)"},
					"topic_b":         {Type: "string", Description: "Second topic (required)"},
					"limit":           {Type: "number", Description: "Maximum results per topic (1-20, default 5)"},
					"response_format": {Type: "string", Description: "Output format: markdown or json", Enum: []string{types.ResponseFormatMarkdown, types.ResponseFormatJSON}, Default: str(types.ResponseFormatMarkdown)},
				},
				Required: []string{"topic_a", "topic_b"},
			},
			Annotations: annReadOnly(),
		},
		{
			Name:        "docs_ai_search",
			Description: "Search documentation and synthesize an AI-powered answer for shaderpack development. Provides code, explanations, and actionable guidance with a specified style: balanced (default), concise, detailed, or code.",
			InputSchema: types.MCPInputSchema{
				Type: "object",
				Properties: map[string]types.MCPProperty{
					"text":            {Type: "string", Description: "Shader development query (required)"},
					"site_id":         {Type: "string", Description: "Optional site ID to scope search"},
					"category":        {Type: "string", Description: "Optional category filter"},
					"limit":           {Type: "number", Description: "Number of results for AI synthesis (1-10, default 5)"},
					"style":           {Type: "string", Description: "Answer style: balanced, concise, detailed, or code", Enum: []string{"balanced", "concise", "detailed", "code"}, Default: str("balanced")},
					"response_format": {Type: "string", Description: "Output format: markdown or json", Enum: []string{types.ResponseFormatMarkdown, types.ResponseFormatJSON}, Default: str(types.ResponseFormatMarkdown)},
				},
				Required: []string{"text"},
			},
			Annotations: annReadOnly(),
		},
	}
}

type callToolParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

func (s *Server) handleToolsCall(req types.MCPRequest) types.MCPResponse {
	var params callToolParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return errorResponse(req.ID, -32602, "Invalid params: "+err.Error())
	}

	timeout := s.requestTimeout
	if timeout <= 0 {
		timeout = defaultRequestTimeout
	}

	start := time.Now()
	respCh := make(chan types.MCPResponse, 1)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				stack := make([]byte, 4096)
				n := runtime.Stack(stack, false)
				s.logger.Printf("PANIC in tool '%s': %v\n%s", params.Name, r, stack[:n])
				respCh <- toolError(req.ID, "Internal error executing tool")
			}
		}()
		respCh <- s.dispatchTool(params.Name, req.ID, params.Arguments)
	}()

	select {
	case resp := <-respCh:
		s.logger.Printf("tool=%s duration=%v", params.Name, time.Since(start))
		return resp
	case <-time.After(timeout):
		s.logger.Printf("tool=%s timed out after %v", params.Name, timeout)
		return toolError(req.ID, fmt.Sprintf("Tool execution timed out after %v", timeout))
	}
}

func (s *Server) dispatchTool(name string, id int, args json.RawMessage) types.MCPResponse {
	switch name {
	case "docs_search", "search":
		return s.toolSearch(id, args)
	case "docs_get_page", "get_page":
		return s.toolGetPage(id, args)
	case "docs_get_chunk":
		return s.toolGetChunk(id, args)
	case "docs_list_sites", "list_sites":
		return s.toolListSites(id, args)
	case "docs_get_site", "get_site":
		return s.toolGetSite(id, args)
	case "docs_list_pages":
		return s.toolListPages(id, args)
	case "docs_list_categories", "list_categories":
		return s.toolListCategories(id, args)
	case "docs_add_site", "add_site":
		return s.toolAddSite(id, args)
	case "docs_remove_site", "remove_site":
		return s.toolRemoveSite(id, args)
	case "docs_crawl_site", "crawl_site":
		return s.toolCrawlSite(id, args)
	case "docs_stats", "stats":
		return s.toolStats(id, args)
	case "docs_suggest":
		return s.toolSuggest(id, args)
	case "docs_connect":
		return s.toolConnect(id, args)
	case "docs_ai_search", "ai_search":
		return s.toolAISearch(id, args)
	default:
		return toolError(id, "Unknown tool: "+name+". Available tools: docs_search, docs_get_page, docs_get_chunk, docs_list_sites, docs_get_site, docs_list_pages, docs_list_categories, docs_add_site, docs_remove_site, docs_crawl_site, docs_stats, docs_suggest, docs_connect, docs_ai_search")
	}
}

func (s *Server) toolSearch(id int, args json.RawMessage) types.MCPResponse {
	var input struct {
		Text           string `json:"text"`
		SiteID         string `json:"site_id"`
		Category       string `json:"category"`
		Limit          int    `json:"limit"`
		Offset         int    `json:"offset"`
		Mode           string `json:"mode"`
		ResponseFormat string `json:"response_format"`
	}
	if err := json.Unmarshal(args, &input); err != nil {
		return toolError(id, "Invalid search params: "+err.Error())
	}
	if input.Text == "" {
		return toolError(id, "Text is required for search")
	}
	if input.Limit <= 0 || input.Limit > 50 {
		input.Limit = 10
	}
	if input.Offset < 0 {
		input.Offset = 0
	}
	if input.Mode == "" {
		input.Mode = types.SearchModeResults
	}
	if input.ResponseFormat == "" {
		input.ResponseFormat = types.ResponseFormatMarkdown
	}

	query := types.SearchQuery{
		Text:     input.Text,
		SiteID:   input.SiteID,
		Category: input.Category,
		Limit:    input.Limit,
	}

	var sites []string
	if input.SiteID != "" {
		sites = []string{input.SiteID}
	}

	results, tookMs := s.reg.SearchAll(sites, query)

	switch input.Mode {
	case types.SearchModeSummary:
		return s.searchModeSummary(id, input, results, tookMs)
	case types.SearchModeAnswer:
		return s.searchModeAnswer(id, input, results, tookMs, "")
	case types.SearchModeConnections:
		return s.searchModeAnswer(id, input, results, tookMs, types.SearchModeConnections)
	case types.SearchModeUnderstand:
		return s.searchModeAnswer(id, input, results, tookMs, types.SearchModeUnderstand)
	default:
		return s.searchModeResults(id, input, results, tookMs)
	}
}

func (s *Server) searchModeResults(id int, input struct {
	Text           string `json:"text"`
	SiteID         string `json:"site_id"`
	Category       string `json:"category"`
	Limit          int    `json:"limit"`
	Offset         int    `json:"offset"`
	Mode           string `json:"mode"`
	ResponseFormat string `json:"response_format"`
}, results []types.SearchResult, tookMs int64) types.MCPResponse {
	total := len(results)

	start := input.Offset
	if start > total {
		start = total
	}
	end := start + input.Limit
	if end > total {
		end = total
	}
	page := results[start:end]
	hasMore := end < total
	nextOffset := 0
	if hasMore {
		nextOffset = end
	}

	// Truncate content to 200 chars
	type resultItem struct {
		ChunkID string  `json:"chunk_id"`
		SiteID  string  `json:"site_id"`
		URL     string  `json:"url"`
		Title   string  `json:"title"`
		Heading string  `json:"heading"`
		Content string  `json:"content"`
		Score   float64 `json:"score"`
	}
	items := make([]resultItem, 0, len(page))
	for _, r := range page {
		items = append(items, resultItem{
			ChunkID: r.ChunkID,
			SiteID:  r.SiteID,
			URL:     r.URL,
			Title:   r.Title,
			Heading: r.Heading,
			Content: truncateContent(r.Content, 200),
			Score:   r.Score,
		})
	}

	if isJSON(input.ResponseFormat) {
		text := mustMarshalJSON(map[string]interface{}{
			"results":    items,
			"total":      total,
			"offset":     input.Offset,
			"limit":      input.Limit,
			"has_more":   hasMore,
			"next_offset": nextOffset,
			"took_ms":    tookMs,
			"query":      input.Text,
			"mode":       input.Mode,
		})
		text = enforceCharLimit(text)
		return toolSuccess(id, text, map[string]interface{}{
			"results":    items,
			"total":      total,
			"offset":     input.Offset,
			"limit":      input.Limit,
			"has_more":   hasMore,
			"next_offset": nextOffset,
			"took_ms":    tookMs,
			"query":      input.Text,
			"mode":       input.Mode,
		})
	}

	text := s.formatSearchResultsMarkdown(page, total, tookMs, input.Offset, input.Limit, hasMore, nextOffset)
	text = enforceCharLimit(text)
	return toolSuccess(id, text, map[string]interface{}{
		"results": items,
		"total":   total,
		"offset":  input.Offset,
		"limit":   input.Limit,
		"has_more": hasMore,
		"next_offset": nextOffset,
		"took_ms": tookMs,
		"query":   input.Text,
		"mode":    input.Mode,
	})
}

func (s *Server) searchModeSummary(id int, input struct {
	Text           string `json:"text"`
	SiteID         string `json:"site_id"`
	Category       string `json:"category"`
	Limit          int    `json:"limit"`
	Offset         int    `json:"offset"`
	Mode           string `json:"mode"`
	ResponseFormat string `json:"response_format"`
}, results []types.SearchResult, tookMs int64) types.MCPResponse {
	if len(results) == 0 {
		return toolSuccess(id, "No documentation found for this query. Try a different search.", map[string]interface{}{
			"query":    input.Text,
			"total":    0,
			"took_ms":  tookMs,
			"ai_used":  false,
			"ai_mode":  "summary",
		})
	}

	if s.ai == nil {
		return s.searchModeResults(id, input, results, tookMs)
	}

	answer, err := s.ai.SynthesizeSummary(results, input.Text)
	if err != nil {
		s.logger.Printf("ai_search: SynthesizeSummary error: %v", err)
		return s.searchModeResults(id, input, results, tookMs)
	}

	text := answer + "\n\n---\n" + s.formatSources(results)
	text = enforceCharLimit(text)

	extra := map[string]interface{}{
		"query":   input.Text,
		"total":   len(results),
		"took_ms": tookMs,
		"ai_used": true,
		"ai_mode": "summary",
	}
	if isJSON(input.ResponseFormat) {
		extra["summary"] = answer
		extra["sources"] = formatResultItems(results)
	}
	return toolSuccess(id, text, extra)
}

func (s *Server) searchModeAnswer(id int, input struct {
	Text           string `json:"text"`
	SiteID         string `json:"site_id"`
	Category       string `json:"category"`
	Limit          int    `json:"limit"`
	Offset         int    `json:"offset"`
	Mode           string `json:"mode"`
	ResponseFormat string `json:"response_format"`
}, results []types.SearchResult, tookMs int64, aiMode string) types.MCPResponse {
	if len(results) == 0 {
		return toolSuccess(id, "No documentation found for this query. Try a different search.", map[string]interface{}{
			"query":    input.Text,
			"total":    0,
			"took_ms":  tookMs,
			"ai_used":  false,
			"ai_mode":  aiMode,
		})
	}

	if s.ai == nil {
		return s.searchModeResults(id, input, results, tookMs)
	}

	mode := input.Mode
	if aiMode != "" {
		mode = aiMode
	}

	answer, err := s.ai.AnswerGeneralQuery(input.Text, results, mode)
	if err != nil {
		s.logger.Printf("ai_search: AnswerGeneralQuery error: %v", err)
		return s.searchModeResults(id, input, results, tookMs)
	}

	text := answer + "\n\n---\n" + s.formatSources(results)
	text = enforceCharLimit(text)

	extra := map[string]interface{}{
		"query":   input.Text,
		"total":   len(results),
		"took_ms": tookMs,
		"ai_used": true,
		"ai_mode": input.Mode,
	}
	if isJSON(input.ResponseFormat) {
		extra["answer"] = answer
		extra["sources"] = formatResultItems(results)
	}
	return toolSuccess(id, text, extra)
}

func formatResultItems(results []types.SearchResult) []map[string]interface{} {
	items := make([]map[string]interface{}, 0, len(results))
	for _, r := range results {
		items = append(items, map[string]interface{}{
			"site_id": r.SiteID,
			"url":     r.URL,
			"title":   r.Title,
			"score":   r.Score,
		})
	}
	return items
}

func (s *Server) formatSearchResultsMarkdown(results []types.SearchResult, total int, tookMs int64, offset, limit int, hasMore bool, nextOffset int) string {
	if len(results) == 0 {
		return fmt.Sprintf("No results found (took %dms)", tookMs)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Search Results\n\n")
	fmt.Fprintf(&b, "**Query:** %s  \n", s.currentQueryFromResults(results))
	fmt.Fprintf(&b, "**Total:** %d  **Showing:** %d-%d of %d  **Took:** %dms\n\n", total, offset+1, offset+len(results), total, tookMs)

	for i, r := range results {
		fmt.Fprintf(&b, "## %d. %s\n", i+offset+1, r.Title)
		fmt.Fprintf(&b, "**Score:** %.4f  \n", r.Score)
		fmt.Fprintf(&b, "**Site:** %s  \n", r.SiteID)
		fmt.Fprintf(&b, "**URL:** %s  \n", r.URL)
		if r.ChunkID != "" {
			fmt.Fprintf(&b, "**Chunk ID:** `%s`  \n", r.ChunkID)
		}
		if r.Heading != "" {
			fmt.Fprintf(&b, "**Section:** %s  \n", r.Heading)
		}
		if r.Content != "" {
			fmt.Fprintf(&b, "\n%s\n", truncateContent(r.Content, 200))
		}
		fmt.Fprintf(&b, "\n")
	}

	if hasMore {
		fmt.Fprintf(&b, "---\n**More results available.** Use offset=%d to get the next page.\n", nextOffset)
	}

	return b.String()
}

func (s *Server) currentQueryFromResults(results []types.SearchResult) string {
	if len(results) == 0 {
		return ""
	}
	return results[0].Title
}

func (s *Server) formatSources(results []types.SearchResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "**Sources:**\n")
	for _, r := range results {
		fmt.Fprintf(&b, "  - [%s](%s) (%.4f)\n", r.Title, r.URL, r.Score)
	}
	return b.String()
}

func (s *Server) toolGetPage(id int, args json.RawMessage) types.MCPResponse {
	var input struct {
		URL            string `json:"url"`
		SiteID         string `json:"site_id"`
		ResponseFormat string `json:"response_format"`
	}
	if err := json.Unmarshal(args, &input); err != nil {
		return toolError(id, "Invalid params: "+err.Error())
	}
	if input.URL == "" {
		return toolError(id, "url is required")
	}
	if input.ResponseFormat == "" {
		input.ResponseFormat = types.ResponseFormatMarkdown
	}

	var siteIDs []string
	if input.SiteID != "" {
		siteIDs = []string{input.SiteID}
	} else {
		sites := s.reg.ListSites()
		for _, site := range sites {
			siteIDs = append(siteIDs, site.ID)
		}
	}

	for _, sid := range siteIDs {
		idx, err := s.reg.LoadIndex(sid)
		if err != nil {
			continue
		}

		meta, ok := idx.PageMetadata[input.URL]
		if !ok {
			continue
		}

		type chunkHeading struct {
			ID      string `json:"id"`
			Heading string `json:"heading"`
			Level   int    `json:"level"`
		}

		var headings []chunkHeading
		for _, c := range idx.Chunks {
			if c.URL == input.URL {
				headings = append(headings, chunkHeading{
					ID:      c.ID,
					Heading: c.Heading,
				})
			}
		}
		if headings == nil {
			headings = []chunkHeading{}
		}

		summary := types.PageSummary{
			URL:         meta.URL,
			Title:       meta.Title,
			Category:    meta.Category,
			Subcategory: meta.Subcategory,
			WordCount:   meta.WordCount,
			ChunkCount:  len(headings),
		}

		if isJSON(input.ResponseFormat) {
			text := mustMarshalJSON(map[string]interface{}{
				"page":     summary,
				"headings": headings,
				"site_id":  sid,
			})
			text = enforceCharLimit(text)
			return toolSuccess(id, text, map[string]interface{}{
				"page":     summary,
				"headings": headings,
				"site_id":  sid,
			})
		}

		var b strings.Builder
		fmt.Fprintf(&b, "# Page: %s\n\n", meta.Title)
		fmt.Fprintf(&b, "**URL:** %s  \n", input.URL)
		fmt.Fprintf(&b, "**Site:** %s  \n", sid)
		fmt.Fprintf(&b, "**Category:** %s  \n", meta.Category)
		if meta.Subcategory != "" {
			fmt.Fprintf(&b, "**Subcategory:** %s  \n", meta.Subcategory)
		}
		fmt.Fprintf(&b, "**Word Count:** %d  \n", meta.WordCount)
		fmt.Fprintf(&b, "**Chunks:** %d\n\n", len(headings))

		if len(headings) > 0 {
			fmt.Fprintf(&b, "## Sections\n\n")
			for _, h := range headings {
				fmt.Fprintf(&b, "- **%s** (`%s`)\n", h.Heading, h.ID)
			}
			fmt.Fprintf(&b, "\nUse `docs_get_chunk` with a chunk ID to read the full content of a section.\n")
		}

		text := enforceCharLimit(b.String())
		return toolSuccess(id, text, map[string]interface{}{
			"page":     summary,
			"headings": headings,
			"site_id":  sid,
		})
	}

	return toolError(id, fmt.Sprintf("Page not found: %s", input.URL))
}

func (s *Server) toolGetChunk(id int, args json.RawMessage) types.MCPResponse {
	var input struct {
		ChunkID        string `json:"chunk_id"`
		SiteID         string `json:"site_id"`
		ResponseFormat string `json:"response_format"`
	}
	if err := json.Unmarshal(args, &input); err != nil {
		return toolError(id, "Invalid params: "+err.Error())
	}
	if input.ChunkID == "" {
		return toolError(id, "chunk_id is required")
	}
	if input.ResponseFormat == "" {
		input.ResponseFormat = types.ResponseFormatMarkdown
	}

	var siteIDs []string
	if input.SiteID != "" {
		siteIDs = []string{input.SiteID}
	} else {
		sites := s.reg.ListSites()
		for _, site := range sites {
			siteIDs = append(siteIDs, site.ID)
		}
	}

	for _, sid := range siteIDs {
		idx, err := s.reg.LoadIndex(sid)
		if err != nil {
			continue
		}

		for _, c := range idx.Chunks {
			if c.ID == input.ChunkID {
				if isJSON(input.ResponseFormat) {
					text := mustMarshalJSON(map[string]interface{}{
						"chunk_id": c.ID,
						"site_id":  c.SiteID,
						"url":      c.URL,
						"title":    c.Title,
						"heading":  c.Heading,
						"content":  c.Content,
						"category": c.Category,
					})
					text = enforceCharLimit(text)
					return toolSuccess(id, text, map[string]interface{}{
						"chunk_id": c.ID,
						"site_id":  c.SiteID,
						"url":      c.URL,
						"title":    c.Title,
						"heading":  c.Heading,
						"content":  c.Content,
						"category": c.Category,
					})
				}

				var b strings.Builder
				fmt.Fprintf(&b, "# %s\n\n", c.Title)
				if c.Heading != "" {
					fmt.Fprintf(&b, "## %s\n\n", c.Heading)
				}
				fmt.Fprintf(&b, "**Site:** %s  \n", c.SiteID)
				fmt.Fprintf(&b, "**URL:** %s  \n", c.URL)
				if c.Category != "" {
					fmt.Fprintf(&b, "**Category:** %s  \n", c.Category)
				}
				fmt.Fprintf(&b, "**Chunk ID:** `%s`\n\n", c.ID)
				fmt.Fprintf(&b, "---\n\n")
				fmt.Fprintf(&b, "%s\n", c.Content)

				text := enforceCharLimit(b.String())
				return toolSuccess(id, text, map[string]interface{}{
					"chunk_id": c.ID,
					"site_id":  c.SiteID,
					"url":      c.URL,
					"title":    c.Title,
					"heading":  c.Heading,
					"content":  c.Content,
					"category": c.Category,
				})
			}
		}
	}

	return toolError(id, fmt.Sprintf("Chunk not found: %s. Use docs_search or docs_list_pages to find valid chunk IDs.", input.ChunkID))
}

func (s *Server) toolListSites(id int, args json.RawMessage) types.MCPResponse {
	var input struct {
		ResponseFormat string `json:"response_format"`
	}
	if err := json.Unmarshal(args, &input); err != nil {
		input.ResponseFormat = types.ResponseFormatMarkdown
	}
	if input.ResponseFormat == "" {
		input.ResponseFormat = types.ResponseFormatMarkdown
	}

	sites := s.reg.ListSites()

	if isJSON(input.ResponseFormat) {
		text := mustMarshalJSON(map[string]interface{}{
			"sites": sites,
			"total": len(sites),
		})
		text = enforceCharLimit(text)
		return toolSuccess(id, text, map[string]interface{}{
			"sites": sites,
			"total": len(sites),
		})
	}

	var b strings.Builder
	if len(sites) == 0 {
		b.WriteString("No sites configured.")
	} else {
		fmt.Fprintf(&b, "# Configured Sites\n\n")
		fmt.Fprintf(&b, "**Total:** %d\n\n", len(sites))
		for _, site := range sites {
			fmt.Fprintf(&b, "## %s (`%s`)\n", site.Name, site.ID)
			if site.SitemapURL != "" {
				fmt.Fprintf(&b, "**Sitemap:** %s  \n", site.SitemapURL)
			}
			fmt.Fprintf(&b, "**Pages:** %d  \n", site.PageCount)
			fmt.Fprintf(&b, "**Chunks:** %d  \n", site.ChunkCount)
			if site.LastIndexedAt != "" {
				fmt.Fprintf(&b, "**Last Indexed:** %s  \n", site.LastIndexedAt)
			}
			fmt.Fprintf(&b, "**Created:** %s\n\n", site.CreatedAt)
		}
	}

	text := enforceCharLimit(b.String())
	return toolSuccess(id, text, map[string]interface{}{
		"sites": sites,
		"total": len(sites),
	})
}

func (s *Server) toolGetSite(id int, args json.RawMessage) types.MCPResponse {
	var input struct {
		SiteID         string `json:"site_id"`
		ResponseFormat string `json:"response_format"`
	}
	if err := json.Unmarshal(args, &input); err != nil {
		return toolError(id, "Invalid params: "+err.Error())
	}
	if input.SiteID == "" {
		return toolError(id, "site_id is required")
	}
	if input.ResponseFormat == "" {
		input.ResponseFormat = types.ResponseFormatMarkdown
	}

	cfg, ok := s.reg.GetSite(input.SiteID)
	if !ok {
		return toolError(id, fmt.Sprintf("Site not found: %s", input.SiteID))
	}

	if isJSON(input.ResponseFormat) {
		text := mustMarshalJSON(cfg)
		text = enforceCharLimit(text)
		return toolSuccess(id, text, map[string]interface{}{
			"site": cfg,
		})
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Site: %s\n\n", cfg.Name)
	fmt.Fprintf(&b, "**ID:** %s  \n", cfg.ID)
	if cfg.SitemapURL != "" {
		fmt.Fprintf(&b, "**Sitemap:** %s  \n", cfg.SitemapURL)
	}
	if cfg.BaseURL != "" {
		fmt.Fprintf(&b, "**Base URL:** %s  \n", cfg.BaseURL)
	}
	if cfg.DiscoverMethod != "" {
		fmt.Fprintf(&b, "**Discovery:** %s  \n", cfg.DiscoverMethod)
	}
	fmt.Fprintf(&b, "**Concurrency:** %d  \n", cfg.Concurrency)
	fmt.Fprintf(&b, "**Delay:** %dms  \n", cfg.RequestDelayMs)
	fmt.Fprintf(&b, "**Pages:** %d  \n", cfg.PageCount)
	fmt.Fprintf(&b, "**Chunks:** %d  \n", cfg.ChunkCount)
	if cfg.LastIndexedAt != "" {
		fmt.Fprintf(&b, "**Last Indexed:** %s  \n", cfg.LastIndexedAt)
	}
	fmt.Fprintf(&b, "**Created:** %s\n", cfg.CreatedAt)

	text := enforceCharLimit(b.String())
	return toolSuccess(id, text, map[string]interface{}{
		"site": cfg,
	})
}

func (s *Server) toolListPages(id int, args json.RawMessage) types.MCPResponse {
	var input struct {
		SiteID         string `json:"site_id"`
		Limit          int    `json:"limit"`
		Offset         int    `json:"offset"`
		ResponseFormat string `json:"response_format"`
	}
	if err := json.Unmarshal(args, &input); err != nil {
		return toolError(id, "Invalid params: "+err.Error())
	}
	if input.SiteID == "" {
		return toolError(id, "site_id is required")
	}
	if input.Limit <= 0 || input.Limit > 100 {
		input.Limit = 20
	}
	if input.Offset < 0 {
		input.Offset = 0
	}
	if input.ResponseFormat == "" {
		input.ResponseFormat = types.ResponseFormatMarkdown
	}

	idx, err := s.reg.LoadIndex(input.SiteID)
	if err != nil {
		return toolError(id, fmt.Sprintf("Failed to load index for '%s': %v", input.SiteID, err))
	}

	// Build sorted page list from metadata
	type pageEntry struct {
		URL         string `json:"url"`
		Title       string `json:"title"`
		Category    string `json:"category"`
		Subcategory string `json:"subcategory"`
		WordCount   int    `json:"word_count"`
		ChunkCount  int    `json:"chunk_count"`
	}

	var allPages []pageEntry
	for urlStr, meta := range idx.PageMetadata {
		chunkCount := 0
		for _, c := range idx.Chunks {
			if c.URL == urlStr {
				chunkCount++
			}
		}
		allPages = append(allPages, pageEntry{
			URL:         meta.URL,
			Title:       meta.Title,
			Category:    meta.Category,
			Subcategory: meta.Subcategory,
			WordCount:   meta.WordCount,
			ChunkCount:  chunkCount,
		})
	}

	sort.Slice(allPages, func(i, j int) bool {
		return allPages[i].Title < allPages[j].Title
	})

	total := len(allPages)
	start := input.Offset
	if start > total {
		start = total
	}
	end := start + input.Limit
	if end > total {
		end = total
	}
	page := allPages[start:end]
	hasMore := end < total
	nextOffset := 0
	if hasMore {
		nextOffset = end
	}

	if isJSON(input.ResponseFormat) {
		text := mustMarshalJSON(map[string]interface{}{
			"pages":       page,
			"total":       total,
			"offset":      input.Offset,
			"limit":       input.Limit,
			"has_more":    hasMore,
			"next_offset": nextOffset,
		})
		text = enforceCharLimit(text)
		return toolSuccess(id, text, map[string]interface{}{
			"pages":       page,
			"total":       total,
			"offset":      input.Offset,
			"limit":       input.Limit,
			"has_more":    hasMore,
			"next_offset": nextOffset,
		})
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Pages for `%s`\n\n", input.SiteID)
	fmt.Fprintf(&b, "**Total:** %d  **Showing:** %d-%d\n\n", total, start+1, end)
	for _, p := range page {
		fmt.Fprintf(&b, "## %s\n", p.Title)
		fmt.Fprintf(&b, "**URL:** %s  \n", p.URL)
		if p.Category != "" {
			fmt.Fprintf(&b, "**Category:** %s  \n", p.Category)
		}
		fmt.Fprintf(&b, "**Words:** %d  **Chunks:** %d\n\n", p.WordCount, p.ChunkCount)
	}
	if hasMore {
		fmt.Fprintf(&b, "---\n**More pages available.** Use offset=%d to continue.\n", nextOffset)
	}

	text := enforceCharLimit(b.String())
	return toolSuccess(id, text, map[string]interface{}{
		"pages":       page,
		"total":       total,
		"offset":      input.Offset,
		"limit":       input.Limit,
		"has_more":    hasMore,
		"next_offset": nextOffset,
	})
}

func (s *Server) toolListCategories(id int, args json.RawMessage) types.MCPResponse {
	var input struct {
		SiteID         string `json:"site_id"`
		ResponseFormat string `json:"response_format"`
	}
	if err := json.Unmarshal(args, &input); err != nil {
		return toolError(id, "Invalid params: "+err.Error())
	}
	if input.SiteID == "" {
		return toolError(id, "site_id is required")
	}
	if input.ResponseFormat == "" {
		input.ResponseFormat = types.ResponseFormatMarkdown
	}

	idx, err := s.reg.LoadIndex(input.SiteID)
	if err != nil {
		return toolError(id, fmt.Sprintf("Failed to load index for '%s': %v", input.SiteID, err))
	}

	type catInfo struct {
		Name       string `json:"name"`
		ChunkCount int    `json:"chunk_count"`
		PageCount  int    `json:"page_count"`
	}

	cats := idx.Categories
	if cats == nil {
		cats = []string{}
	}

	var catList []catInfo
	for _, c := range cats {
		chunkCount := 0
		pageSet := make(map[string]bool)
		for _, chunk := range idx.Chunks {
			if chunk.Category == c {
				chunkCount++
				pageSet[chunk.URL] = true
			}
		}
		catList = append(catList, catInfo{
			Name:       c,
			ChunkCount: chunkCount,
			PageCount:  len(pageSet),
		})
	}

	sort.Slice(catList, func(i, j int) bool {
		return catList[i].Name < catList[j].Name
	})

	if isJSON(input.ResponseFormat) {
		text := mustMarshalJSON(map[string]interface{}{
			"categories": catList,
			"site_id":    input.SiteID,
			"total":      len(catList),
		})
		text = enforceCharLimit(text)
		return toolSuccess(id, text, map[string]interface{}{
			"categories": catList,
			"site_id":    input.SiteID,
			"total":      len(catList),
		})
	}

	var b strings.Builder
	if len(catList) == 0 {
		fmt.Fprintf(&b, "No categories found for site '%s'.", input.SiteID)
	} else {
		fmt.Fprintf(&b, "# Categories for `%s`\n\n", input.SiteID)
		fmt.Fprintf(&b, "**Total:** %d\n\n", len(catList))
		for _, c := range catList {
			fmt.Fprintf(&b, "- **%s:** %d chunks across %d pages\n", c.Name, c.ChunkCount, c.PageCount)
		}
	}

	text := enforceCharLimit(b.String())
	return toolSuccess(id, text, map[string]interface{}{
		"categories": catList,
		"site_id":    input.SiteID,
		"total":      len(catList),
	})
}

func (s *Server) toolAddSite(id int, args json.RawMessage) types.MCPResponse {
	var input struct {
		Name           string `json:"name"`
		SitemapURL     string `json:"sitemap_url"`
		BaseURL        string `json:"base_url"`
		DiscoverMethod string `json:"discover_method"`
		DiscoverFilter string `json:"discover_filter"`
		PagePath       string `json:"page_path"`
		URLFilter      string `json:"url_filter"`
	}
	if err := json.Unmarshal(args, &input); err != nil {
		return toolError(id, "Invalid params: "+err.Error())
	}
	if input.Name == "" {
		return toolError(id, "name is required")
	}

	cfg, err := s.reg.AddSite(input.Name, input.SitemapURL, input.BaseURL, input.DiscoverMethod, input.DiscoverFilter, input.PagePath, input.URLFilter)
	if err != nil {
		return toolError(id, fmt.Sprintf("Failed to add site: %v", err))
	}

	source := cfg.SitemapURL
	if source == "" {
		source = cfg.BaseURL
	}
	text := fmt.Sprintf("**Site added successfully!**\n\n**Name:** %s\n**ID:** `%s`\n**Source:** %s\n\nUse `docs_crawl_site` with site_id `%s` to start crawling.", cfg.Name, cfg.ID, source, cfg.ID)

	return toolSuccess(id, text, map[string]interface{}{
		"site": cfg,
	})
}

func (s *Server) toolRemoveSite(id int, args json.RawMessage) types.MCPResponse {
	var input struct {
		SiteID string `json:"site_id"`
	}
	if err := json.Unmarshal(args, &input); err != nil {
		return toolError(id, "Invalid params: "+err.Error())
	}
	if input.SiteID == "" {
		return toolError(id, "site_id is required")
	}

	if err := s.reg.RemoveSite(input.SiteID); err != nil {
		return toolError(id, fmt.Sprintf("Failed to remove site: %v", err))
	}

	return toolSuccess(id, fmt.Sprintf("Site removed: `%s`", input.SiteID), map[string]interface{}{
		"removed": true,
		"site_id": input.SiteID,
	})
}

func (s *Server) toolCrawlSite(id int, args json.RawMessage) types.MCPResponse {
	var input struct {
		SiteID string `json:"site_id"`
	}
	if err := json.Unmarshal(args, &input); err != nil {
		return toolError(id, "Invalid params: "+err.Error())
	}
	if input.SiteID == "" {
		return toolError(id, "site_id is required")
	}

	cfg, ok := s.reg.GetSite(input.SiteID)
	if !ok {
		return toolError(id, fmt.Sprintf("Site not found: %s", input.SiteID))
	}

	go s.crawlSite(cfg)

	return toolSuccess(id, fmt.Sprintf("Crawl started for site '%s' (%s). The crawl runs in the background.",
		input.SiteID, cfg.Name), map[string]interface{}{
		"started": true,
		"site_id": input.SiteID,
	})
}

func (s *Server) crawlSite(cfg *types.SiteConfig) {
	s.logger.Printf("crawl_site: starting crawl for '%s' (%s)", cfg.ID, cfg.Name)

	cr := crawler.New(cfg.Concurrency, cfg.RequestDelayMs)

	urls, err := cr.DiscoverURLs(cfg)
	if err != nil {
		s.logger.Printf("crawl_site: discover URLs failed for '%s': %v", cfg.ID, err)
		return
	}
	s.logger.Printf("crawl_site: discovered %d URLs for '%s'", len(urls), cfg.ID)

	results := cr.CrawlAll(urls)
	s.logger.Printf("crawl_site: crawled %d pages for '%s'", len(results), cfg.ID)

	var pages []types.Page
	var allChunks []types.Chunk
	catSet := make(map[string]bool)
	totalWords := 0

	for _, r := range results {
		if r.Error != nil || r.Status != 200 {
			continue
		}

		ep := extract.FromHTML(r.HTML, r.URL)

		page := types.Page{
			URL:         r.URL,
			Title:       ep.Title,
			Description: ep.Description,
			Content:     ep.Content,
			Category:    ep.Category,
			Subcategory: ep.Subcategory,
			CrawledAt:   time.Now(),
			WordCount:   len(strings.Fields(ep.Content)),
		}
		for _, h := range ep.Headings {
			page.Headings = append(page.Headings, types.Heading{
				Level:   h.Level,
				Text:    h.Text,
				Content: h.Content,
			})
		}
		pages = append(pages, page)
		totalWords += page.WordCount
		if page.Category != "" {
			catSet[page.Category] = true
		}

		chunks := extract.ChunkByHeadings(ep, r.URL)
		for i := range chunks {
			allChunks = append(allChunks, types.Chunk{
				ID:       chunks[i].ID,
				SiteID:   cfg.ID,
				URL:      chunks[i].URL,
				Title:    chunks[i].Title,
				Heading:  chunks[i].Heading,
				Content:  chunks[i].Content,
				Category: ep.Category,
				Tokens:   len(strings.Fields(chunks[i].Content)),
			})
		}
	}

	var categories []string
	for c := range catSet {
		categories = append(categories, c)
	}
	sort.Strings(categories)

	pageMeta := make(map[string]types.PageMeta, len(pages))
	for _, p := range pages {
		pageMeta[p.URL] = types.PageMeta{
			URL:         p.URL,
			Title:       p.Title,
			Category:    p.Category,
			Subcategory: p.Subcategory,
			WordCount:   p.WordCount,
		}
	}

	tfidf := registry.BuildTFIDF(allChunks)
	norms := registry.PrecomputeNorms(tfidf)
	tfidf.IDFCache = registry.PrecomputeIDFCache(tfidf)

	idx := &types.SiteIndex{
		Version:      "2.0.0",
		SiteID:       cfg.ID,
		CrawledAt:    time.Now().UTC(),
		Pages:        len(pages),
		TotalChunks:  len(allChunks),
		TotalWords:   totalWords,
		Categories:   categories,
		Chunks:       allChunks,
		PageMetadata: pageMeta,
		TFIDF:        *tfidf,
		Norms:        norms,
	}

	if err := s.reg.SaveIndex(cfg.ID, idx); err != nil {
		s.logger.Printf("crawl_site: save index failed for '%s': %v", cfg.ID, err)
		return
	}

	s.logger.Printf("crawl_site: completed for '%s' - %d pages, %d chunks", cfg.ID, len(pages), len(allChunks))
}

func (s *Server) toolStats(id int, args json.RawMessage) types.MCPResponse {
	var input struct {
		ResponseFormat string `json:"response_format"`
	}
	if err := json.Unmarshal(args, &input); err != nil {
		input.ResponseFormat = types.ResponseFormatMarkdown
	}
	if input.ResponseFormat == "" {
		input.ResponseFormat = types.ResponseFormatMarkdown
	}

	st := s.reg.GetStats()

	if isJSON(input.ResponseFormat) {
		text := mustMarshalJSON(st)
		text = enforceCharLimit(text)
		return toolSuccess(id, text, map[string]interface{}{
			"stats": st,
		})
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Server Statistics\n\n")
	fmt.Fprintf(&b, "**Version:** %s  \n", st.Version)
	fmt.Fprintf(&b, "**Uptime:** %s  \n", st.Uptime)
	fmt.Fprintf(&b, "**Total Sites:** %d  \n", st.TotalSites)
	fmt.Fprintf(&b, "**Total Pages:** %d  \n", st.TotalPages)
	fmt.Fprintf(&b, "**Total Chunks:** %d  \n", st.TotalChunks)
	fmt.Fprintf(&b, "**Total Words:** %d  \n", st.TotalWords)
	fmt.Fprintf(&b, "**Loaded Sites:** %d\n", st.LoadedSites)

	text := enforceCharLimit(b.String())
	return toolSuccess(id, text, map[string]interface{}{
		"stats": st,
	})
}

func (s *Server) toolSuggest(id int, args json.RawMessage) types.MCPResponse {
	var input struct {
		Text           string `json:"text"`
		Mode           string `json:"mode"`
		SiteID         string `json:"site_id"`
		Limit          int    `json:"limit"`
		ResponseFormat string `json:"response_format"`
	}
	if err := json.Unmarshal(args, &input); err != nil {
		return toolError(id, "Invalid params: "+err.Error())
	}
	if input.Text == "" {
		return toolError(id, "text is required")
	}
	if input.Limit <= 0 || input.Limit > 20 {
		input.Limit = 10
	}
	if input.Mode == "" {
		input.Mode = types.SuggestModeTerms
	}
	if input.ResponseFormat == "" {
		input.ResponseFormat = types.ResponseFormatMarkdown
	}

	switch input.Mode {
	case types.SuggestModeTerms:
		return s.suggestTerms(id, input)
	case types.SuggestModeRelated:
		return s.suggestRelated(id, input)
	case types.SuggestModeConnections:
		return s.suggestConnections(id, input)
	default:
		return toolError(id, fmt.Sprintf("Unknown suggest mode: %s. Use: terms, related, or connections", input.Mode))
	}
}

func (s *Server) suggestTerms(id int, input struct {
	Text           string `json:"text"`
	Mode           string `json:"mode"`
	SiteID         string `json:"site_id"`
	Limit          int    `json:"limit"`
	ResponseFormat string `json:"response_format"`
}) types.MCPResponse {
	var siteIDs []string
	if input.SiteID != "" {
		siteIDs = []string{input.SiteID}
	} else {
		sites := s.reg.ListSites()
		for _, site := range sites {
			siteIDs = append(siteIDs, site.ID)
		}
	}

	vocabTerms := make(map[string]bool)
	for _, sid := range siteIDs {
		idx, err := s.reg.LoadIndex(sid)
		if err != nil {
			continue
		}
		for term := range idx.TFIDF.Vocabulary {
			vocabTerms[term] = true
		}
	}

	query := strings.ToLower(input.Text)
	var matches []string
	for term := range vocabTerms {
		if strings.Contains(term, query) || strings.Contains(query, term) {
			matches = append(matches, term)
		}
	}

	sort.Slice(matches, func(i, j int) bool {
		// Prefer exact prefix matches
		qi, qj := strings.HasPrefix(matches[i], query), strings.HasPrefix(matches[j], query)
		if qi != qj {
			return qi
		}
		return matches[i] < matches[j]
	})

	if len(matches) > input.Limit {
		matches = matches[:input.Limit]
	}

	if isJSON(input.ResponseFormat) {
		text := mustMarshalJSON(map[string]interface{}{
			"suggestions": matches,
			"total":       len(matches),
			"query":       input.Text,
			"mode":        input.Mode,
		})
		text = enforceCharLimit(text)
		return toolSuccess(id, text, map[string]interface{}{
			"suggestions": matches,
			"total":       len(matches),
			"query":       input.Text,
			"mode":        input.Mode,
		})
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Term Suggestions for \"%s\"\n\n", input.Text)
	if len(matches) == 0 {
		b.WriteString("No related terms found in the index vocabulary.")
	} else {
		for _, m := range matches {
			fmt.Fprintf(&b, "- %s\n", m)
		}
	}

	text := enforceCharLimit(b.String())
	return toolSuccess(id, text, map[string]interface{}{
		"suggestions": matches,
		"total":       len(matches),
		"query":       input.Text,
		"mode":        input.Mode,
	})
}

func (s *Server) suggestRelated(id int, input struct {
	Text           string `json:"text"`
	Mode           string `json:"mode"`
	SiteID         string `json:"site_id"`
	Limit          int    `json:"limit"`
	ResponseFormat string `json:"response_format"`
}) types.MCPResponse {
	query := types.SearchQuery{
		Text:  input.Text,
		Limit: input.Limit,
	}
	var sites []string
	if input.SiteID != "" {
		sites = []string{input.SiteID}
	}
	results, _ := s.reg.SearchAll(sites, query)

	termFreq := make(map[string]int)
	for _, r := range results {
		words := strings.Fields(strings.ToLower(r.Title + " " + r.Heading + " " + truncateContent(r.Content, 100)))
		for _, w := range words {
			w = strings.Trim(w, ".,;:!?\"'()[]{}/\\")
			if len(w) > 3 {
				termFreq[w]++
			}
		}
	}

	type termCount struct {
		Term  string `json:"term"`
		Count int    `json:"count"`
	}
	var terms []termCount
	for t, c := range termFreq {
		terms = append(terms, termCount{t, c})
	}
	sort.Slice(terms, func(i, j int) bool {
		return terms[i].Count > terms[j].Count
	})
	if len(terms) > input.Limit {
		terms = terms[:input.Limit]
	}

	if isJSON(input.ResponseFormat) {
		text := mustMarshalJSON(map[string]interface{}{
			"related_terms": terms,
			"total":         len(terms),
			"query":         input.Text,
			"mode":          input.Mode,
		})
		text = enforceCharLimit(text)
		return toolSuccess(id, text, map[string]interface{}{
			"related_terms": terms,
			"total":         len(terms),
			"query":         input.Text,
			"mode":          input.Mode,
		})
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Related Terms for \"%s\"\n\n", input.Text)
	if len(terms) == 0 {
		b.WriteString("No related terms found.")
	} else {
		for _, t := range terms {
			fmt.Fprintf(&b, "- **%s** (%d occurrences)\n", t.Term, t.Count)
		}
	}

	text := enforceCharLimit(b.String())
	return toolSuccess(id, text, map[string]interface{}{
		"related_terms": terms,
		"total":         len(terms),
		"query":         input.Text,
		"mode":          input.Mode,
	})
}

func (s *Server) suggestConnections(id int, input struct {
	Text           string `json:"text"`
	Mode           string `json:"mode"`
	SiteID         string `json:"site_id"`
	Limit          int    `json:"limit"`
	ResponseFormat string `json:"response_format"`
}) types.MCPResponse {
	query := types.SearchQuery{
		Text:  input.Text,
		Limit: input.Limit * 3,
	}
	var sites []string
	if input.SiteID != "" {
		sites = []string{input.SiteID}
	}
	results, _ := s.reg.SearchAll(sites, query)

	siteGroups := make(map[string][]types.SearchResult)
	for _, r := range results {
		siteGroups[r.SiteID] = append(siteGroups[r.SiteID], r)
	}

	type siteGroup struct {
		SiteID string              `json:"site_id"`
		Count  int                 `json:"count"`
		Top    []types.SearchResult `json:"top"`
	}

	var groups []siteGroup
	for sid, res := range siteGroups {
		top := res
		if len(top) > input.Limit {
			top = top[:input.Limit]
		}
		groups = append(groups, siteGroup{
			SiteID: sid,
			Count:  len(res),
			Top:    top,
		})
	}
	sort.Slice(groups, func(i, j int) bool {
		return groups[i].Count > groups[j].Count
	})

	if isJSON(input.ResponseFormat) {
		text := mustMarshalJSON(map[string]interface{}{
			"site_groups": groups,
			"total_sites": len(groups),
			"total_hits":  len(results),
			"query":       input.Text,
			"mode":        input.Mode,
		})
		text = enforceCharLimit(text)
		return toolSuccess(id, text, map[string]interface{}{
			"site_groups": groups,
			"total_sites": len(groups),
			"total_hits":  len(results),
			"query":       input.Text,
			"mode":        input.Mode,
		})
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Connections for \"%s\"\n\n", input.Text)
	fmt.Fprintf(&b, "**Total hits:** %d across **%d sites**\n\n", len(results), len(groups))
	for _, g := range groups {
		fmt.Fprintf(&b, "## %s (%d hits)\n\n", g.SiteID, g.Count)
		for _, r := range g.Top {
			fmt.Fprintf(&b, "- [%s](%s) (%.4f)\n", r.Title, r.URL, r.Score)
		}
		fmt.Fprintf(&b, "\n")
	}

	text := enforceCharLimit(b.String())
	return toolSuccess(id, text, map[string]interface{}{
		"site_groups": groups,
		"total_sites": len(groups),
		"total_hits":  len(results),
		"query":       input.Text,
		"mode":        input.Mode,
	})
}

func (s *Server) toolConnect(id int, args json.RawMessage) types.MCPResponse {
	var input struct {
		TopicA         string `json:"topic_a"`
		TopicB         string `json:"topic_b"`
		Limit          int    `json:"limit"`
		ResponseFormat string `json:"response_format"`
	}
	if err := json.Unmarshal(args, &input); err != nil {
		return toolError(id, "Invalid params: "+err.Error())
	}
	if input.TopicA == "" || input.TopicB == "" {
		return toolError(id, "Both topic_a and topic_b are required")
	}
	if input.Limit <= 0 || input.Limit > 20 {
		input.Limit = 5
	}
	if input.ResponseFormat == "" {
		input.ResponseFormat = types.ResponseFormatMarkdown
	}

	queryA := types.SearchQuery{Text: input.TopicA, Limit: input.Limit}
	queryB := types.SearchQuery{Text: input.TopicB, Limit: input.Limit}

	resultsA, tookA := s.reg.SearchAll(nil, queryA)
	resultsB, tookB := s.reg.SearchAll(nil, queryB)

	if s.ai != nil && len(resultsA) > 0 && len(resultsB) > 0 {
		s.logger.Printf("docs_connect: synthesizing connection between '%s' and '%s'", input.TopicA, input.TopicB)
		connection, err := s.ai.SynthesizeConnections(input.TopicA, input.TopicB, resultsA, resultsB)
		if err != nil {
			s.logger.Printf("docs_connect: AI error: %v", err)
			return s.connectSideBySide(id, input, resultsA, resultsB, tookA, tookB)
		}

		text := connection + "\n\n---\n"
		text += fmt.Sprintf("**Topic A:** %s (%d results, %dms)\n", input.TopicA, len(resultsA), tookA)
		text += fmt.Sprintf("**Topic B:** %s (%d results, %dms)\n", input.TopicB, len(resultsB), tookB)
		text += "\n### Sources for " + input.TopicA + "\n"
		text += s.formatSources(resultsA)
		text += "\n### Sources for " + input.TopicB + "\n"
		text += s.formatSources(resultsB)
		text = enforceCharLimit(text)

		extra := map[string]interface{}{
			"topic_a":    input.TopicA,
			"topic_b":    input.TopicB,
			"ai_used":    true,
			"results_a":  len(resultsA),
			"results_b":  len(resultsB),
			"took_a_ms":  tookA,
			"took_b_ms":  tookB,
		}
		if isJSON(input.ResponseFormat) {
			extra["connection"] = connection
			extra["sources_a"] = formatResultItems(resultsA)
			extra["sources_b"] = formatResultItems(resultsB)
		}
		return toolSuccess(id, text, extra)
	}

	return s.connectSideBySide(id, input, resultsA, resultsB, tookA, tookB)
}

func (s *Server) connectSideBySide(id int, input struct {
	TopicA         string `json:"topic_a"`
	TopicB         string `json:"topic_b"`
	Limit          int    `json:"limit"`
	ResponseFormat string `json:"response_format"`
}, resultsA, resultsB []types.SearchResult, tookA, tookB int64) types.MCPResponse {
	if isJSON(input.ResponseFormat) {
		text := mustMarshalJSON(map[string]interface{}{
			"topic_a": map[string]interface{}{
				"query":   input.TopicA,
				"results": formatResultItems(resultsA),
				"took_ms": tookA,
			},
			"topic_b": map[string]interface{}{
				"query":   input.TopicB,
				"results": formatResultItems(resultsB),
				"took_ms": tookB,
			},
			"ai_used": false,
		})
		text = enforceCharLimit(text)
		return toolSuccess(id, text, map[string]interface{}{
			"topic_a": map[string]interface{}{
				"query":   input.TopicA,
				"results": resultsA,
				"took_ms": tookA,
			},
			"topic_b": map[string]interface{}{
				"query":   input.TopicB,
				"results": resultsB,
				"took_ms": tookB,
			},
			"ai_used": false,
		})
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Connect: \"%s\" ↔ \"%s\"\n\n", input.TopicA, input.TopicB)
	b.WriteString("*AI not available. Showing side-by-side results.*\n\n")

	fmt.Fprintf(&b, "## %s (%d results, %dms)\n\n", input.TopicA, len(resultsA), tookA)
	if len(resultsA) == 0 {
		b.WriteString("No results found.\n\n")
	} else {
		for _, r := range resultsA {
			fmt.Fprintf(&b, "- [%s](%s) (%.4f) — %s\n", r.Title, r.URL, r.Score, truncateContent(r.Content, 100))
		}
		fmt.Fprintf(&b, "\n")
	}

	fmt.Fprintf(&b, "## %s (%d results, %dms)\n\n", input.TopicB, len(resultsB), tookB)
	if len(resultsB) == 0 {
		b.WriteString("No results found.\n\n")
	} else {
		for _, r := range resultsB {
			fmt.Fprintf(&b, "- [%s](%s) (%.4f) — %s\n", r.Title, r.URL, r.Score, truncateContent(r.Content, 100))
		}
		fmt.Fprintf(&b, "\n")
	}

	text := enforceCharLimit(b.String())
	return toolSuccess(id, text, map[string]interface{}{
		"topic_a": map[string]interface{}{
			"query":   input.TopicA,
			"results": resultsA,
			"took_ms": tookA,
		},
		"topic_b": map[string]interface{}{
			"query":   input.TopicB,
			"results": resultsB,
			"took_ms": tookB,
		},
		"ai_used": false,
	})
}

func (s *Server) toolAISearch(id int, args json.RawMessage) types.MCPResponse {
	var input struct {
		Text           string `json:"text"`
		SiteID         string `json:"site_id"`
		Category       string `json:"category"`
		Limit          int    `json:"limit"`
		Style          string `json:"style"`
		ResponseFormat string `json:"response_format"`
	}
	if err := json.Unmarshal(args, &input); err != nil {
		return toolError(id, "Invalid ai_search params: "+err.Error())
	}
	if input.Text == "" {
		return toolError(id, "text is required")
	}
	if input.Limit <= 0 || input.Limit > 10 {
		input.Limit = 5
	}
	switch input.Style {
	case "concise", "detailed", "code", "balanced":
	default:
		input.Style = "balanced"
	}
	if input.ResponseFormat == "" {
		input.ResponseFormat = types.ResponseFormatMarkdown
	}

	if s.ai == nil {
		return toolError(id, "AI client not configured. Set AI config in config.json. Falling back to docs_search is recommended.")
	}

	query := types.SearchQuery{
		Text:     input.Text,
		SiteID:   input.SiteID,
		Category: input.Category,
		Limit:    input.Limit,
	}

	var sites []string
	if input.SiteID != "" {
		sites = []string{input.SiteID}
	}

	results, tookMs := s.reg.SearchAll(sites, query)
	if len(results) == 0 {
		return toolSuccess(id, "No documentation found for this query. Try a different search.", map[string]interface{}{
			"query":    input.Text,
			"total":    0,
			"took_ms":  tookMs,
			"ai_used":  false,
		})
	}

	s.logger.Printf("ai_search: synthesizing %d results for '%s' (style=%s)", len(results), input.Text, input.Style)

	answer, err := s.ai.AnswerShaderQuery(input.Text, results, input.Style)
	if err != nil {
		s.logger.Printf("ai_search: AI error: %v", err)
		return toolSuccess(id, fmt.Sprintf("Search found %d results, but AI synthesis failed: %v\n\nRaw results:\n%s",
			len(results), err, s.formatSearchResultsMarkdown(results, len(results), tookMs, 0, len(results), false, 0)),
			map[string]interface{}{
				"query":    input.Text,
				"total":    len(results),
				"took_ms":  tookMs,
				"ai_used":  false,
				"ai_error": err.Error(),
			})
	}

	fullText := answer + "\n\n---\n**Sources:**\n"
	for _, r := range results {
		fullText += fmt.Sprintf("  - [%s](%s) (%.4f)\n", r.Title, r.URL, r.Score)
	}
	fullText = enforceCharLimit(fullText)

	extra := map[string]interface{}{
		"query":   input.Text,
		"total":   len(results),
		"took_ms": tookMs,
		"ai_used": true,
		"sources": formatResultItems(results),
		"style":   input.Style,
	}
	if isJSON(input.ResponseFormat) {
		extra["answer"] = answer
	}
	return toolSuccess(id, fullText, extra)
}

func (s *Server) handleResourcesList(req types.MCPRequest) types.MCPResponse {
	sites := s.reg.ListSites()
	resources := make([]map[string]interface{}, 0, len(sites)*2)

	for _, site := range sites {
		resources = append(resources, map[string]interface{}{
			"uri":         fmt.Sprintf("site://%s", site.ID),
			"name":        fmt.Sprintf("Site: %s", site.Name),
			"mimeType":    "application/json",
			"description": fmt.Sprintf("Configuration for site '%s'", site.Name),
		})
		resources = append(resources, map[string]interface{}{
			"uri":         fmt.Sprintf("doc://%s/", site.ID),
			"name":        fmt.Sprintf("Pages: %s", site.Name),
			"mimeType":    "application/json",
			"description": fmt.Sprintf("Documentation pages for site '%s'", site.Name),
		})
	}

	return successResponse(req.ID, map[string]interface{}{
		"resources": resources,
	})
}

func (s *Server) handleResourcesRead(req types.MCPRequest) types.MCPResponse {
	var params struct {
		URI string `json:"uri"`
	}
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return errorResponse(req.ID, -32602, "Invalid params: "+err.Error())
	}
	if params.URI == "" {
		return errorResponse(req.ID, -32602, "uri is required")
	}

	if strings.HasPrefix(params.URI, "site://") {
		return s.readSiteResource(req.ID, params.URI)
	}

	if strings.HasPrefix(params.URI, "doc://") {
		return s.readDocResource(req.ID, params.URI)
	}

	return errorResponse(req.ID, -32000, fmt.Sprintf("Unknown resource: %s", params.URI))
}

func (s *Server) readSiteResource(id int, uri string) types.MCPResponse {
	path := strings.TrimPrefix(uri, "site://")
	siteID := path

	cfg, ok := s.reg.GetSite(siteID)
	if !ok {
		return errorResponse(id, -32000, fmt.Sprintf("Site not found: %s", siteID))
	}

	return successResponse(id, map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"uri":      uri,
				"mimeType": "application/json",
				"text":     mustMarshalJSON(cfg),
			},
		},
	})
}

func (s *Server) readDocResource(id int, uri string) types.MCPResponse {
	path := strings.TrimPrefix(uri, "doc://")
	slashIdx := strings.Index(path, "/")
	if slashIdx < 0 || slashIdx == len(path)-1 {
		return errorResponse(id, -32000, fmt.Sprintf("Invalid doc URI: %s. Use doc://{site_id}/{url}", uri))
	}

	siteID := path[:slashIdx]
	pageURL, err := url.PathUnescape(path[slashIdx+1:])
	if err != nil {
		return errorResponse(id, -32000, fmt.Sprintf("Invalid URL encoding: %v", err))
	}

	idx, err := s.reg.LoadIndex(siteID)
	if err != nil {
		return errorResponse(id, -32000, fmt.Sprintf("Failed to load index for '%s': %v", siteID, err))
	}

	meta, ok := idx.PageMetadata[pageURL]
	if !ok {
		return errorResponse(id, -32000, fmt.Sprintf("Page not found: %s", pageURL))
	}

	var headings []map[string]interface{}
	for _, c := range idx.Chunks {
		if c.URL == pageURL {
			headings = append(headings, map[string]interface{}{
				"id":      c.ID,
				"heading": c.Heading,
			})
		}
	}

	pageInfo := map[string]interface{}{
		"url":         meta.URL,
		"title":       meta.Title,
		"category":    meta.Category,
		"subcategory": meta.Subcategory,
		"word_count":  meta.WordCount,
		"chunk_count": len(headings),
		"chunks":      headings,
	}

	return successResponse(id, map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"uri":      uri,
				"mimeType": "application/json",
				"text":     mustMarshalJSON(pageInfo),
			},
		},
	})
}

func (s *Server) handlePromptsList(req types.MCPRequest) types.MCPResponse {
	prompts := []types.MCPPrompt{
		{
			Name:        "search_docs",
			Description: "Search documentation and get AI-synthesized answers",
			Arguments: []types.MCPPromptArgument{
				{Name: "query", Description: "Search query", Required: true},
				{Name: "mode", Description: "Search mode: results, summary, or answer (default: answer)", Required: false},
			},
		},
		{
			Name:        "summarize_site",
			Description: "Get a summary of a documentation site",
			Arguments: []types.MCPPromptArgument{
				{Name: "site_id", Description: "Site ID to summarize", Required: true},
			},
		},
	}

	return successResponse(req.ID, map[string]interface{}{
		"prompts": prompts,
	})
}

func (s *Server) handlePromptsGet(req types.MCPRequest) types.MCPResponse {
	var params struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments,omitempty"`
	}
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return errorResponse(req.ID, -32602, "Invalid params: "+err.Error())
	}
	if params.Name == "" {
		return errorResponse(req.ID, -32602, "name is required")
	}

	switch params.Name {
	case "search_docs":
		return s.promptSearchDocs(req.ID, params.Arguments)
	case "summarize_site":
		return s.promptSummarizeSite(req.ID, params.Arguments)
	default:
		return errorResponse(req.ID, -32601, "Unknown prompt: "+params.Name)
	}
}

func (s *Server) promptSearchDocs(id int, args json.RawMessage) types.MCPResponse {
	var input struct {
		Query string `json:"query"`
		Mode  string `json:"mode"`
	}
	if args != nil {
		json.Unmarshal(args, &input)
	}
	if input.Mode == "" {
		input.Mode = "answer"
	}

	messages := []map[string]interface{}{
		{
			"role": "system",
			"content": fmt.Sprintf(`You are a documentation search assistant. The user wants to learn about: %s

Available tools:
- docs_search — search documentation with mode=%s
- docs_get_page — get page metadata and headings
- docs_get_chunk — read full content of a specific chunk

1. First, use docs_search with mode="%s" to find relevant information
2. If you need more detail, use docs_get_page then docs_get_chunk to drill down
3. Synthesize a comprehensive answer from what you find`, input.Query, input.Mode, input.Mode),
		},
		{
			"role": "user",
			"content": fmt.Sprintf("Search for and explain: %s", input.Query),
		},
	}

	return successResponse(id, map[string]interface{}{
		"description": fmt.Sprintf("Search documentation for: %s (mode: %s)", input.Query, input.Mode),
		"messages":    messages,
	})
}

func (s *Server) promptSummarizeSite(id int, args json.RawMessage) types.MCPResponse {
	var input struct {
		SiteID string `json:"site_id"`
	}
	if args != nil {
		json.Unmarshal(args, &input)
	}
	siteID := input.SiteID
	if siteID == "" {
		siteID = "unknown"
	}

	cfg, ok := s.reg.GetSite(siteID)
	var siteInfo string
	if ok {
		siteInfo = fmt.Sprintf("Site: %s (%s)\nPages: %d\nChunks: %d\nLast Indexed: %s",
			cfg.Name, cfg.ID, cfg.PageCount, cfg.ChunkCount, cfg.LastIndexedAt)
	} else {
		siteInfo = fmt.Sprintf("Site ID: %s (not found in registry)", siteID)
	}

	messages := []map[string]interface{}{
		{
			"role": "system",
			"content": fmt.Sprintf(`You are a documentation site summarizer. The user wants a summary of this site:

%s

Available tools:
- docs_get_site — get site configuration
- docs_list_pages — list pages with pagination
- docs_get_page — get page metadata and headings
- docs_get_chunk — read full content of a chunk

1. Get the site config with docs_get_site
2. List the pages with docs_list_pages
3. Optionally drill into key pages to understand the content
4. Produce a concise summary of what the site covers`, siteInfo),
		},
		{
			"role": "user",
			"content": fmt.Sprintf("Summarize the documentation site: %s", siteID),
		},
	}

	return successResponse(id, map[string]interface{}{
		"description": fmt.Sprintf("Summarize documentation site: %s", siteID),
		"messages":    messages,
	})
}
