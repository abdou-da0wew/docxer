//go:build unit

package unit

import (
	"strings"
	"testing"

	"github.com/neowspack/docxer/pkg/extract"
)

func TestExtractFromHTMLTables(t *testing.T) {
	html := `<html><body><table><tr><th>Name</th><th>Value</th></tr><tr><td>Alpha</td><td>100</td></tr></table></body></html>`
	page := extract.FromHTML(html, "https://example.com")
	if !strings.Contains(page.Content, "Name") {
		t.Error("table th content should appear in content")
	}
	if !strings.Contains(page.Content, "Alpha") {
		t.Error("table td content should appear in content")
	}
}

func TestExtractFromHTMLLinks(t *testing.T) {
	html := `<html><body><a href="https://example.com/page1">Page 1</a><a href="/relative">Relative</a><a href="mailto:test@example.com">Email</a></body></html>`
	page := extract.FromHTML(html, "https://example.com")
	if len(page.Links) == 0 {
		t.Fatal("expected at least one link")
	}
	foundExternal := false
	foundRelative := false
	for _, l := range page.Links {
		if l == "https://example.com/page1" {
			foundExternal = true
		}
		if l == "/relative" {
			foundRelative = true
		}
	}
	if !foundExternal {
		t.Error("expected external link https://example.com/page1")
	}
	if !foundRelative {
		t.Error("expected relative link /relative")
	}
}

func TestExtractFromHTMLImages(t *testing.T) {
	html := `<html><body><p>Start</p><img src="pic.png" alt="A picture"/><p>End</p></body></html>`
	page := extract.FromHTML(html, "https://example.com")
	if !strings.Contains(page.Content, "Start") {
		t.Error("content should contain text before image")
	}
	if !strings.Contains(page.Content, "End") {
		t.Error("content should contain text after image")
	}
}

func TestExtractFromHTMLNavigation(t *testing.T) {
	html := `<html><body><nav><a href="/home">Home</a><a href="/about">About</a></nav><main><h1>Title</h1><p>Real content</p></main></body></html>`
	page := extract.FromHTML(html, "https://example.com")
	if strings.Contains(page.Content, "Home") {
		t.Error("nav content should be excluded from page content")
	}
	if strings.Contains(page.Content, "About") {
		t.Error("nav content should be excluded from page content")
	}
	if !strings.Contains(page.Content, "Real content") {
		t.Error("main content should be present")
	}
}

func TestExtractChunkByHeadingsLargeContent(t *testing.T) {
	page := extract.Page{
		Title: "Big Page",
		Headings: []extract.Heading{
			{Level: 1, Text: "Section A", Content: strings.Repeat("a", 500)},
			{Level: 2, Text: "Section B", Content: strings.Repeat("b", 300)},
			{Level: 3, Text: "Section C", Content: strings.Repeat("c", 700)},
		},
		Content: strings.Repeat("x", 1500),
	}
	chunks := extract.ChunkByHeadings(page, "https://example.com/big")
	if len(chunks) != 3 {
		t.Fatalf("expected 3 chunks, got %d", len(chunks))
	}
	for i, ch := range chunks {
		if ch.Content == "" {
			t.Errorf("chunk %d has empty content", i)
		}
		if strings.Contains(ch.Content, "Section") {
			t.Errorf("chunk %d content should not contain heading text", i)
		}
	}
}

func TestExtractChunkSizes(t *testing.T) {
	page := extract.Page{
		Title: "Sizes",
		Headings: []extract.Heading{
			{Level: 1, Text: "Small", Content: "short"},
			{Level: 2, Text: "Medium", Content: strings.Repeat("m", 200)},
			{Level: 3, Text: "Large", Content: strings.Repeat("l", 500)},
		},
	}
	chunks := extract.ChunkByHeadings(page, "https://example.com/sizes")
	if len(chunks) != 3 {
		t.Fatalf("expected 3 chunks, got %d", len(chunks))
	}
	if len(chunks[0].Content) < len("short") {
		t.Error("chunk 0 content too short")
	}
	if len(chunks[1].Content) < 200 {
		t.Error("chunk 1 content should be at least 200 chars")
	}
	if len(chunks[2].Content) < 500 {
		t.Error("chunk 2 content should be at least 500 chars")
	}
}
