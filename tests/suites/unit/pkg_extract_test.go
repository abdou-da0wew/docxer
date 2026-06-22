//go:build unit

package unit

import (
	"strings"
	"testing"

	"github.com/neowspack/docxer/pkg/extract"
)

func TestPkgFromHTMLBasic(t *testing.T) {
	html := `<html><head><title>Test Page</title></head><body><h1>Heading 1</h1><p>Some content here.</p></body></html>`
	page := extract.FromHTML(html, "https://example.com")
	if page.Title != "Test Page" {
		t.Errorf("Title: got %q, want %q", page.Title, "Test Page")
	}
	if !strings.Contains(page.Content, "Heading 1") {
		t.Errorf("Content should contain heading text")
	}
}

func TestFromHTMLNoTitle(t *testing.T) {
	html := `<html><head></head><body><p>No title here</p></body></html>`
	page := extract.FromHTML(html, "https://example.com")
	if page.Title != "" {
		t.Errorf("Title should be empty, got %q", page.Title)
	}
}

func TestFromHTMLMultipleHeadings(t *testing.T) {
	html := `<html><body><h1>Main Title</h1><p>Intro text</p><h2>Section 1</h2><p>Section content</p><h3>Subsection</h3><p>Sub content</p></body></html>`
	page := extract.FromHTML(html, "https://example.com")
	if len(page.Headings) < 1 {
		t.Fatal("expected at least one heading")
	}
	if page.Headings[0].Text != "Main Title" {
		t.Errorf("First heading: got %q, want %q", page.Headings[0].Text, "Main Title")
	}
}

func TestFromHTMLScriptStyle(t *testing.T) {
	html := `<html><head><title>Test</title></head><body><h1>Visible</h1><p>Visible text</p><script>alert('hidden')</script><style>.hidden{color:red}</style></body></html>`
	page := extract.FromHTML(html, "https://example.com")
	if strings.Contains(page.Content, "hidden") {
		t.Error("script/style content should be excluded")
	}
	if !strings.Contains(page.Content, "Visible") {
		t.Error("visible content should be present")
	}
}

func TestFromHTMLEmptyBody(t *testing.T) {
	html := `<html><head></head><body></body></html>`
	page := extract.FromHTML(html, "https://example.com")
	if page.Title != "" {
		t.Errorf("expected empty title, got %q", page.Title)
	}
}

func TestFromHTMLInvalidHTML(t *testing.T) {
	html := `<not valid> html <<>> ><`
	page := extract.FromHTML(html, "https://example.com")
	_ = page
}

func TestPkgChunkByHeadingsBasic(t *testing.T) {
	page := extract.Page{
		Title: "Test",
		Headings: []extract.Heading{
			{Level: 1, Text: "Intro", Content: "Introduction content here"},
			{Level: 2, Text: "Details", Content: "Detailed content here"},
		},
		Content: "Full content",
	}
	chunks := extract.ChunkByHeadings(page, "https://example.com/page")
	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(chunks))
	}
	if chunks[0].Heading != "Intro" {
		t.Errorf("first chunk heading: got %q, want %q", chunks[0].Heading, "Intro")
	}
}

func TestPkgChunkByHeadingsNoHeadings(t *testing.T) {
	page := extract.Page{
		Title:   "No Headings",
		Content: "Just some plain content without any headings.",
	}
	chunks := extract.ChunkByHeadings(page, "https://example.com/page")
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}
	if chunks[0].Heading != "Overview" {
		t.Errorf("heading: got %q, want %q", chunks[0].Heading, "Overview")
	}
}

func TestPkgChunkByHeadingsEmpty(t *testing.T) {
	page := extract.Page{}
	chunks := extract.ChunkByHeadings(page, "https://example.com/page")
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk for empty page with Overview fallback, got %d", len(chunks))
	}
	if chunks[0].Heading != "Overview" {
		t.Errorf("heading: got %q, want %q", chunks[0].Heading, "Overview")
	}
}

func TestPkgChunkByHeadingsContent(t *testing.T) {
	page := extract.Page{
		Title: "Sections",
		Headings: []extract.Heading{
			{Level: 1, Text: "First", Content: "First section content"},
			{Level: 2, Text: "Second", Content: "Second section content"},
		},
	}
	chunks := extract.ChunkByHeadings(page, "https://example.com/sections")
	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(chunks))
	}
	if !strings.Contains(chunks[0].Content, "First section") {
		t.Errorf("chunk 0 should contain 'First section'")
	}
	if !strings.Contains(chunks[1].Content, "Second section") {
		t.Errorf("chunk 1 should contain 'Second section'")
	}
}

func TestSanitizeURL(t *testing.T) {
	page := extract.Page{
		Title:   "Test",
		Content: "Content",
	}
	chunks := extract.ChunkByHeadings(page, "https://example.com/my-page")
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}
	id := chunks[0].ID
	if !strings.HasPrefix(id, "example_com") {
		t.Errorf("ID should start with sanitized URL, got %q", id)
	}
	if !strings.HasSuffix(id, "overview") {
		t.Errorf("ID should end with 'overview', got %q", id)
	}
}

func TestSanitizeSpecialChars(t *testing.T) {
	page := extract.Page{
		Title: "Test",
		Headings: []extract.Heading{
			{Level: 1, Text: "Special:Chars & Stuff", Content: "Content here"},
		},
	}
	chunks := extract.ChunkByHeadings(page, "https://example.com/special?foo=bar#frag")
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}
	id := chunks[0].ID
	if strings.Contains(id, "#") {
		t.Errorf("ID should not contain '#', got %q", id)
	}
	if strings.Contains(id, " ") {
		t.Errorf("ID should not contain spaces, got %q", id)
	}
}
