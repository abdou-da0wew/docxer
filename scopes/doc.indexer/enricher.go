package docindexer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/neowspack/docxer/core/types"
)

type AISummary struct {
	ChunkID  string `json:"chunk_id"`
	Summary  string `json:"summary"`
	SiteID   string `json:"site_id,omitempty"`
	URL      string `json:"url,omitempty"`
	Title    string `json:"title,omitempty"`
}

type Client struct {
	baseURL    string
	model      string
	apiKey     string
	httpClient *http.Client
	maxRetries int
	batchSize  int
}

func NewClient(baseURL, model, apiKey string, maxRetries, batchSize int) *Client {
	if baseURL == "" {
		baseURL = "https://opencode.ai/zen/v1/chat/completions"
	}
	if model == "" {
		model = "nemotron-3-ultra-free"
	}
	if maxRetries <= 0 {
		maxRetries = 3
	}
	if batchSize <= 0 {
		batchSize = DefaultBatchSize
	}

	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		model:      model,
		apiKey:     apiKey,
		maxRetries: maxRetries,
		batchSize:  batchSize,
		httpClient: &http.Client{
			Timeout: 180 * time.Second,
		},
	}
}

func (c *Client) SummarizeChunk(chunk *types.Chunk) (*AISummary, error) {
	truncated := truncate(chunk.Content, 3000)

	systemMsg := "role: technical documentation summarizer\ntask: Summarize the following text in 1-2 concise sentences.\noutput: TOON format with section \"summary\""

	req := types.ChatRequest{
		Model: c.model,
		Messages: []types.ChatMessage{
			{Role: "system", Content: systemMsg},
			{Role: "user", Content: fmt.Sprintf("text:\n%s\n", indentTOON(truncated))},
		},
	}

	var resp types.ChatResponse
	if err := c.doRequest(req, &resp); err != nil {
		return nil, err
	}

	summary := &AISummary{
		ChunkID: chunk.ID,
		SiteID:  chunk.SiteID,
		URL:     chunk.URL,
		Title:   chunk.Title,
	}

	if len(resp.Choices) == 0 {
		words := strings.Fields(truncated)
		n := min(50, len(words))
		summary.Summary = strings.Join(words[:n], " ") + "..."
		return summary, nil
	}

	answer := parseToonAnswer(resp.Choices[0].Message.Content)
	if answer.Summary != "" {
		summary.Summary = answer.Summary
	} else {
		summary.Summary = strings.TrimSpace(resp.Choices[0].Message.Content)
	}

	return summary, nil
}

func (c *Client) BatchSummarize(chunks []*types.Chunk) ([]*types.Chunk, error) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sem := make(chan struct{}, c.batchSize)
	type result struct {
		chunk *types.Chunk
		err   error
	}
	resCh := make(chan result, len(chunks))
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)
		sem <- struct{}{}

		go func(ch *types.Chunk) {
			defer wg.Done()
			defer func() { <-sem }()

			if ctx.Err() != nil {
				return
			}

			summary, err := c.SummarizeChunk(ch)
			if err != nil {
				log.Printf("AI enrichment failed for %s: %v", ch.ID, err)
				cancel()
				resCh <- result{err: err}
				return
			}

			ch.Summary = summary.Summary
			resCh <- result{chunk: ch}
		}(chunk)
	}

	wg.Wait()
	close(resCh)

	var firstErr error
	updated := make([]*types.Chunk, 0, len(chunks))
	for res := range resCh {
		if res.err != nil && firstErr == nil {
			firstErr = res.err
		}
		if res.chunk != nil {
			updated = append(updated, res.chunk)
		}
	}

	if firstErr != nil {
		return nil, firstErr
	}
	return updated, nil
}

const categoryPrompt = `Given the following documentation page title and content, categorize it into one of the provided categories. Return ONLY a JSON object with "category" and "subcategory" fields.

Title: %s
Content: %s
Existing categories: %v

Response format: {"category": "...", "subcategory": "..."}`

func (c *Client) DetectCategory(title string, content string, existingCategories []string) (category string, subcategory string, err error) {
	truncated := truncate(content, 2000)

	req := types.ChatRequest{
		Model: c.model,
		Messages: []types.ChatMessage{
			{Role: "system", Content: "You are a documentation categorizer. Return only valid JSON."},
			{Role: "user", Content: fmt.Sprintf(categoryPrompt, title, truncated, existingCategories)},
		},
	}

	var resp types.ChatResponse
	if err := c.doRequest(req, &resp); err != nil {
		log.Printf("AI category detection failed: %v", err)
		return "", "", nil
	}

	if len(resp.Choices) == 0 {
		return "", "", nil
	}

	raw := strings.TrimSpace(resp.Choices[0].Message.Content)
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start == -1 || end == -1 || end <= start {
		return "", "", nil
	}

	var result struct {
		Category    string `json:"category"`
		Subcategory string `json:"subcategory"`
	}
	if err := json.Unmarshal([]byte(raw[start:end+1]), &result); err != nil {
		return "", "", nil
	}

	return result.Category, result.Subcategory, nil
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
		"summary":                func(v string) { answer.Summary = v },
		"implementation":         func(v string) { answer.Implementation = v },
		"implementation_details": func(v string) { answer.Implementation = v },
		"key_uniforms_samplers":  func(v string) { answer.KeyUniformsSamplers = v },
		"uniforms_samplers":      func(v string) { answer.KeyUniformsSamplers = v },
		"caveats_performance":    func(v string) { answer.CaveatsPerformance = v },
		"caveats":                func(v string) { answer.CaveatsPerformance = v },
		"related_documentation":  func(v string) { answer.RelatedDocumentation = v },
		"sources":                func(v string) { answer.RelatedDocumentation = v },
		"code_snippet":           func(v string) { answer.CodeSnippet = v },
		"code":                   func(v string) { answer.CodeSnippet = v },
		"glsl":                   func(v string) { answer.CodeSnippet = v },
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

		colonIdx := strings.Index(trimmed, ":")
		if colonIdx > 0 && colonIdx == len(trimmed)-1 && !strings.Contains(trimmed[:colonIdx], " ") {
			flushSection()
			sectionBuf.Reset()
			currentSection = strings.TrimSuffix(trimmed, ":")
			continue
		}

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
