package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/neowspack/docxer/pkg/types"
)

// ---------------------------------------------------------------------------
// TOON formatting helpers
// ---------------------------------------------------------------------------

func toonTable(name string, records []map[string]string) string {
	if len(records) == 0 {
		return ""
	}
	fields := make([]string, 0, len(records[0]))
	for k := range records[0] {
		fields = append(fields, k)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s[%d]{%s}:\n", name, len(records), strings.Join(fields, ","))
	for _, rec := range records {
		vals := make([]string, len(fields))
		for i, f := range fields {
			v := rec[f]
			if needsQuote(v) {
				v = escapeTOON(v)
			}
			vals[i] = v
		}
		fmt.Fprintf(&b, "  %s\n", strings.Join(vals, ","))
	}
	return b.String()
}

func toonSection(heading string, body string) string {
	if body == "" {
		return ""
	}
	return fmt.Sprintf("%s:\n%s\n", heading, indentTOON(body))
}

func needsQuote(s string) bool {
	if s == "" {
		return true
	}
	for _, r := range s {
		if r == ',' || r == '"' || r == '\n' || r == ':' || unicode.IsSpace(r) {
			return true
		}
	}
	return false
}

func escapeTOON(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	s = strings.ReplaceAll(s, "\n", "\\n")
	return "\"" + s + "\""
}

func indentTOON(s string) string {
	lines := strings.Split(s, "\n")
	var b strings.Builder
	for _, line := range lines {
		b.WriteString("  ")
		b.WriteString(line)
		b.WriteString("\n")
	}
	return b.String()
}

func toonObject(fields map[string]string) string {
	var b strings.Builder
	for k, v := range fields {
		if needsQuote(v) {
			v = escapeTOON(v)
		}
		fmt.Fprintf(&b, "%s: %s\n", k, v)
	}
	return b.String()
}

// ---------------------------------------------------------------------------
// TOON response parser
// ---------------------------------------------------------------------------

type ToonAnswer struct {
	Summary              string `json:"summary"`
	Implementation       string `json:"implementation"`
	KeyUniformsSamplers  string `json:"key_uniforms_samplers"`
	CaveatsPerformance   string `json:"caveats_performance"`
	RelatedDocumentation string `json:"related_documentation"`
	CodeSnippet          string `json:"code_snippet"`
}

func parseToonAnswer(text string) ToonAnswer {
	answer := ToonAnswer{}
	lines := strings.Split(text, "\n")
	currentSection := ""
	var sectionBuf strings.Builder

	sectionKeys := map[string]func(string){
		"summary":               func(v string) { answer.Summary = v },
		"implementation":        func(v string) { answer.Implementation = v },
		"implementation_details": func(v string) { answer.Implementation = v },
		"key_uniforms_samplers": func(v string) { answer.KeyUniformsSamplers = v },
		"uniforms_samplers":     func(v string) { answer.KeyUniformsSamplers = v },
		"caveats_performance":   func(v string) { answer.CaveatsPerformance = v },
		"caveats":               func(v string) { answer.CaveatsPerformance = v },
		"related_documentation": func(v string) { answer.RelatedDocumentation = v },
		"sources":               func(v string) { answer.RelatedDocumentation = v },
		"code_snippet":          func(v string) { answer.CodeSnippet = v },
		"code":                  func(v string) { answer.CodeSnippet = v },
		"glsl":                  func(v string) { answer.CodeSnippet = v },
	}

	flushSection := func() {
		content := strings.TrimSpace(sectionBuf.String())
		if content == "" || currentSection == "" {
			return
		}
		if fn, ok := sectionKeys[currentSection]; ok {
			fn(content)
		}
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Check for section header: "word:" at start (possibly indented), no spaces inside the word
		colonIdx := strings.Index(trimmed, ":")
		if colonIdx > 0 && colonIdx == len(trimmed)-1 && !strings.Contains(trimmed[:colonIdx], " ") {
			flushSection()
			sectionBuf.Reset()
			currentSection = strings.TrimSuffix(trimmed, ":")
			continue
		}

		// Skip the header line itself if it starts with a known section key + colon + non-space (inline TOON like "key: value")
		if colonIdx > 0 && !strings.Contains(trimmed[:colonIdx], " ") {
			key := trimmed[:colonIdx]
			rest := strings.TrimSpace(trimmed[colonIdx+1:])
			if _, ok := sectionKeys[key]; ok {
				flushSection()
				sectionBuf.Reset()
				currentSection = key
				if rest != "" {
					sectionBuf.WriteString(rest)
					sectionBuf.WriteString("\n")
				}
				continue
			}
		}

		sectionBuf.WriteString(line)
		sectionBuf.WriteString("\n")
	}
	flushSection()

	return answer
}

func formatToonAnswer(answer ToonAnswer) string {
	var b strings.Builder
	b.WriteString("=== AI-Synthesized Answer ===\n\n")

	if answer.Summary != "" {
		b.WriteString(answer.Summary)
		b.WriteString("\n\n")
	}

	sections := []struct {
		title   string
		content string
	}{
		{"Implementation Details", answer.Implementation},
		{"Key Uniforms & Samplers", answer.KeyUniformsSamplers},
		{"Code", answer.CodeSnippet},
		{"Caveats & Performance", answer.CaveatsPerformance},
		{"Related Documentation", answer.RelatedDocumentation},
	}

	for _, s := range sections {
		if s.content == "" {
			continue
		}
		b.WriteString(s.title)
		b.WriteString(":\n")
		b.WriteString(indentTOON(s.content))
		b.WriteString("\n")
	}

	return b.String()
}

// ---------------------------------------------------------------------------
// Prompt construction
// ---------------------------------------------------------------------------

const shaderSystemPromptTOON = `role: expert Minecraft shaderpack developer (Iris, GLSL 330+)
task: Given search results + query, synthesize actionable shader guidance
rules:
  - use exact GLSL uniform/sampler/attribute names
  - state which shader pass the code belongs in
  - include working GLSL code when relevant
  - note version/performance trade-offs
  - cite doc URLs
  - suggest next topics
output sections (TOON format):
  summary: "overview"
  implementation: "step-by-step with code references"
  key_uniforms_samplers: "relevant uniforms and their roles"
  code_snippet: "working GLSL code"
  caveats_performance: "constraints and notes"
  related_documentation: "cited URLs"
detail:
  concise: "3-5 sentences, no code unless essential"
  code: "focus on working GLSL code"
  detailed: "thorough explanation with theory and alternatives"
  balanced: "clear explanation with practical code"`

func NewShaderPrompt(results []types.SearchResult, query string) string {
	var b strings.Builder

	b.WriteString("query: ")
	b.WriteString(escapeTOON(query))
	b.WriteString("\n\n")

	rows := make([]map[string]string, 0, len(results))
	for _, r := range results {
		content := r.Content
		if len(content) > 600 {
			content = content[:300] + "\n...[truncated]...\n" + content[len(content)-300:]
		}
		rows = append(rows, map[string]string{
			"title":   r.Title,
			"url":     r.URL,
			"section": r.Heading,
			"score":   fmt.Sprintf("%.4f", r.Score),
			"content": content,
		})
	}

	b.WriteString(toonTable("results", rows))

	return b.String()
}

// ---------------------------------------------------------------------------
// AI Client
// ---------------------------------------------------------------------------

type Client struct {
	baseURL          string
	model            string
	apiKey           string
	httpClient       *http.Client
	maxRetries       int
	temperature      *float64
	topP             *float64
	maxTokens        *int
	presencePenalty  *float64
	frequencyPenalty *float64
}

func New(cfg types.AIConfig) *Client {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://opencode.ai/zen/v1/chat/completions"
	}
	if cfg.Model == "" {
		cfg.Model = "nemotron-3-ultra-free"
	}
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = 3
	}
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 5
	}

	return &Client{
		baseURL:          strings.TrimRight(cfg.BaseURL, "/"),
		model:            cfg.Model,
		apiKey:           cfg.APIKey,
		maxRetries:       cfg.MaxRetries,
		temperature:      cfg.Temperature,
		topP:             cfg.TopP,
		maxTokens:        cfg.MaxTokens,
		presencePenalty:  cfg.PresencePenalty,
		frequencyPenalty: cfg.FrequencyPenalty,
		httpClient: &http.Client{
			Timeout: 180 * time.Second,
		},
	}
}

func (c *Client) newRequest(model string, messages []types.ChatMessage, overrides ...func(*types.ChatRequest)) types.ChatRequest {
	req := types.ChatRequest{
		Model:            model,
		Messages:         messages,
		Stream:           false,
		Temperature:      c.temperature,
		TopP:             c.topP,
		MaxTokens:        c.maxTokens,
		PresencePenalty:  c.presencePenalty,
		FrequencyPenalty: c.frequencyPenalty,
	}
	for _, o := range overrides {
		o(&req)
	}
	return req
}

func temp(v float64) func(*types.ChatRequest) {
	return func(r *types.ChatRequest) { r.Temperature = &v }
}

func maxTokens(v int) func(*types.ChatRequest) {
	return func(r *types.ChatRequest) { r.MaxTokens = &v }
}

func (c *Client) Summarize(text string) (string, error) {
	truncated := truncate(text, 3000)

	systemMsg := "role: technical documentation summarizer\ntask: Summarize the following text in 1-2 concise sentences.\noutput: TOON format with section \"summary\""

	req := c.newRequest(c.model, []types.ChatMessage{
		{Role: "system", Content: systemMsg},
		{Role: "user", Content: fmt.Sprintf("text:\n%s\n", indentTOON(truncated))},
	}, temp(0.15))

	var resp types.ChatResponse
	if err := c.doRequest(req, &resp); err != nil {
		return "", err
	}

	if len(resp.Choices) == 0 {
		words := strings.Fields(truncated)
		n := min(50, len(words))
		return strings.Join(words[:n], " ") + "...", nil
	}

	answer := parseToonAnswer(resp.Choices[0].Message.Content)
	if answer.Summary != "" {
		return answer.Summary, nil
	}
	return strings.TrimSpace(resp.Choices[0].Message.Content), nil
}

func (c *Client) BatchSummarize(chunks []types.Chunk, batchSize int) {
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, batchSize)

	for i := range chunks {
		wg.Add(1)
		sem <- struct{}{}

		go func(ch *types.Chunk) {
			defer wg.Done()
			defer func() { <-sem }()

			summary, err := c.Summarize(ch.Content)
			if err != nil {
				log.Printf("AI summary failed for %s: %v", ch.ID, err)
				summary = truncate(ch.Content, 200)
			}

			mu.Lock()
			ch.Summary = summary
			mu.Unlock()
		}(&chunks[i])
	}

	wg.Wait()
}

func (c *Client) AnswerShaderQuery(query string, results []types.SearchResult, detail string) (string, error) {
	if len(results) == 0 {
		return "No documentation results found to synthesize from.", nil
	}

	userPrompt := NewShaderPrompt(results, query)
	totalChars := len(userPrompt) + len(shaderSystemPromptTOON)
	if totalChars > 8000 {
		maxResults := 0
		chars := len(shaderSystemPromptTOON)
		for i, r := range results {
			estimated := len(r.Title) + min(len(r.Content), 600) + 200
			if chars+estimated > 7000 {
				break
			}
			maxResults = i + 1
			chars += estimated
		}
		if maxResults < 1 {
			maxResults = 1
		}
		results = results[:maxResults]
		userPrompt = NewShaderPrompt(results, query)
	}

	styleNote := ""
	switch detail {
	case "concise":
		styleNote = "detail: concise"
	case "code":
		styleNote = "detail: code"
	case "detailed":
		styleNote = "detail: detailed"
	default:
		styleNote = "detail: balanced"
	}

	systemMsg := shaderSystemPromptTOON + "\n" + styleNote

	req := c.newRequest(c.model, []types.ChatMessage{
		{Role: "system", Content: systemMsg},
		{Role: "user", Content: userPrompt},
	}, temp(0.35))

	var resp types.ChatResponse
	if err := c.doRequest(req, &resp); err != nil {
		return "", fmt.Errorf("AI query failed: %w", err)
	}

	if len(resp.Choices) == 0 {
		return fmt.Sprintf("AI returned no response for query: %s", query), nil
	}

	raw := resp.Choices[0].Message.Content
	answer := parseToonAnswer(raw)
	formatted := formatToonAnswer(answer)
	if strings.TrimSpace(formatted) == "=== AI-Synthesized Answer ===" {
		return raw, nil
	}
	return formatted, nil
}

const generalSystemPrompt = `role: technical documentation analyst
task: Given search results and a query, synthesize an informative answer.
rules:
  - cite source URLs in your answer
  - explain concepts clearly
  - connect related ideas when relevant
  - when mode is 'connections' or 'understand', explain how different pieces relate
output: comprehensive answer with sources.`

func (c *Client) AnswerGeneralQuery(query string, results []types.SearchResult, mode string) (string, error) {
	if c == nil {
		return "", fmt.Errorf("AI client is nil")
	}
	if len(results) == 0 {
		return "No documentation results found to synthesize from.", nil
	}

	userPrompt := NewShaderPrompt(results, query)
	totalChars := len(userPrompt) + len(generalSystemPrompt)
	if totalChars > 8000 {
		maxResults := 0
		chars := len(generalSystemPrompt)
		for i, r := range results {
			estimated := len(r.Title) + min(len(r.Content), 600) + 200
			if chars+estimated > 7000 {
				break
			}
			maxResults = i + 1
			chars += estimated
		}
		if maxResults < 1 {
			maxResults = 1
		}
		results = results[:maxResults]
		userPrompt = NewShaderPrompt(results, query)
	}

	styleNote := ""
	switch mode {
	case "concise":
		styleNote = "mode: concise"
	case "detailed":
		styleNote = "mode: detailed"
	case "connections":
		styleNote = "mode: connections"
	case "understand":
		styleNote = "mode: understand"
	default:
		styleNote = "mode: balanced"
	}

	systemMsg := generalSystemPrompt + "\n" + styleNote

	tempVal := 0.5
	if mode == "connections" || mode == "understand" {
		tempVal = 0.65
	}

	req := c.newRequest(c.model, []types.ChatMessage{
		{Role: "system", Content: systemMsg},
		{Role: "user", Content: userPrompt},
	}, temp(tempVal))

	var resp types.ChatResponse
	if err := c.doRequest(req, &resp); err != nil {
		return "", fmt.Errorf("AI query failed: %w", err)
	}

	if len(resp.Choices) == 0 {
		return fmt.Sprintf("AI returned no response for query: %s", query), nil
	}

	return strings.TrimSpace(resp.Choices[0].Message.Content), nil
}

const connectionSystemPrompt = `role: technical documentation analyst
task: Given search results for two topics, explain how they connect and relate.
rules:
  - identify shared concepts, dependencies, and interfaces
  - explain the relationship in clear terms
  - cite specific URLs as evidence
  - if they don't directly connect, explain the bridge concepts
output: structured explanation of connections with sources.`

func (c *Client) SynthesizeConnections(topicA, topicB string, resultsA, resultsB []types.SearchResult) (string, error) {
	if c == nil {
		return "", fmt.Errorf("AI client is nil")
	}
	if len(resultsA) == 0 || len(resultsB) == 0 {
		return fmt.Sprintf("Insufficient results to connect %q and %q.", topicA, topicB), nil
	}

	tableA := NewShaderPrompt(resultsA, topicA)
	tableB := NewShaderPrompt(resultsB, topicB)

	var b strings.Builder
	b.WriteString("topic_A:\n")
	b.WriteString(indentTOON(escapeTOON(topicA)))
	b.WriteString("\n")
	b.WriteString(tableA)
	b.WriteString("\ntopic_B:\n")
	b.WriteString(indentTOON(escapeTOON(topicB)))
	b.WriteString("\n")
	b.WriteString(tableB)

	userPrompt := b.String()
	totalChars := len(userPrompt) + len(connectionSystemPrompt)
	if totalChars > 8000 {
		truncA := resultsA
		truncB := resultsB
		chars := len(connectionSystemPrompt)
		limit := 3500
		for i, r := range resultsA {
			estimated := len(r.Title) + min(len(r.Content), 600) + 200
			if chars+estimated > limit {
				truncA = resultsA[:i]
				break
			}
			chars += estimated
			truncA = resultsA[:i+1]
		}
		for i, r := range resultsB {
			estimated := len(r.Title) + min(len(r.Content), 600) + 200
			if chars+estimated > 7000 {
				truncB = resultsB[:i]
				break
			}
			chars += estimated
			truncB = resultsB[:i+1]
		}
		tableA = NewShaderPrompt(truncA, topicA)
		tableB = NewShaderPrompt(truncB, topicB)
		b.Reset()
		b.WriteString("topic_A:\n")
		b.WriteString(indentTOON(escapeTOON(topicA)))
		b.WriteString("\n")
		b.WriteString(tableA)
		b.WriteString("\ntopic_B:\n")
		b.WriteString(indentTOON(escapeTOON(topicB)))
		b.WriteString("\n")
		b.WriteString(tableB)
		userPrompt = b.String()
	}

	req := c.newRequest(c.model, []types.ChatMessage{
		{Role: "system", Content: connectionSystemPrompt},
		{Role: "user", Content: userPrompt},
	}, temp(0.65))

	var resp types.ChatResponse
	if err := c.doRequest(req, &resp); err != nil {
		return "", fmt.Errorf("AI connection synthesis failed: %w", err)
	}

	if len(resp.Choices) == 0 {
		return fmt.Sprintf("AI returned no response for connection between %q and %q.", topicA, topicB), nil
	}

	return strings.TrimSpace(resp.Choices[0].Message.Content), nil
}

const summarySystemPrompt = `role: technical documentation summarizer
task: Given search results and a query, produce a concise, informative summary.
rules:
  - extract the most important information
  - organize logically
  - cite URLs when referencing specific sources
  - keep it under 500 words
output: summary with key points and sources.`

func (c *Client) SynthesizeSummary(results []types.SearchResult, query string) (string, error) {
	if c == nil {
		return "", fmt.Errorf("AI client is nil")
	}
	if len(results) == 0 {
		return "No documentation results found to summarize.", nil
	}

	userPrompt := NewShaderPrompt(results, query)
	totalChars := len(userPrompt) + len(summarySystemPrompt)
	if totalChars > 8000 {
		maxResults := 0
		chars := len(summarySystemPrompt)
		for i, r := range results {
			estimated := len(r.Title) + min(len(r.Content), 600) + 200
			if chars+estimated > 7000 {
				break
			}
			maxResults = i + 1
			chars += estimated
		}
		if maxResults < 1 {
			maxResults = 1
		}
		results = results[:maxResults]
		userPrompt = NewShaderPrompt(results, query)
	}

	req := c.newRequest(c.model, []types.ChatMessage{
		{Role: "system", Content: summarySystemPrompt},
		{Role: "user", Content: userPrompt},
	}, temp(0.25))

	var resp types.ChatResponse
	if err := c.doRequest(req, &resp); err != nil {
		return "", fmt.Errorf("AI summary synthesis failed: %w", err)
	}

	if len(resp.Choices) == 0 {
		return fmt.Sprintf("AI returned no summary for query: %s", query), nil
	}

	return strings.TrimSpace(resp.Choices[0].Message.Content), nil
}

func (c *Client) doRequest(reqBody types.ChatRequest, respBody *types.ChatResponse) error {
	var lastErr error

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt*2) * time.Second)
		}

		body, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("marshal: %w", err)
		}

		req, err := http.NewRequest("POST", c.baseURL, bytes.NewReader(body))
		if err != nil {
			return fmt.Errorf("create request: %w", err)
		}

		req.Header.Set("Content-Type", "application/json")
		if c.apiKey != "" {
			req.Header.Set("Authorization", "Bearer "+c.apiKey)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("http: %w", err)
			continue
		}

		respBytes, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("read: %w", err)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("API %d: %s", resp.StatusCode, string(respBytes))
			continue
		}

		if err := json.Unmarshal(respBytes, respBody); err != nil {
			lastErr = fmt.Errorf("unmarshal: %w", err)
			continue
		}

		return nil
	}

	return fmt.Errorf("max retries: %w", lastErr)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen/2] + "\n...[truncated]...\n" + s[len(s)-maxLen/2:]
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
