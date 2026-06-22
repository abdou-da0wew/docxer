//go:build unit

package unit

import (
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/neowspack/docxer/scopes/doc.extractor"
)

func TestFromHTMLBasic(t *testing.T) {
	html := `<html><head><title>Test Page</title></head><body>
		<h1>Introduction</h1>
		<p>This is the introduction content that explains the topic.</p>
		<h2>Details</h2>
		<p>More detailed content here for testing purposes.</p>
	</body></html>`

	chunks, err := docextractor.FromHTML(html, "http://example.com/page", 10000)
	if err != nil {
		t.Fatalf("FromHTML returned error: %v", err)
	}

	if len(chunks) == 0 {
		t.Fatal("expected at least one chunk")
	}

	for _, c := range chunks {
		if c.ID == "" {
			t.Error("chunk has empty ID")
		}
		if c.Content == "" {
			t.Error("chunk has empty Content")
		}
	}

	if len(chunks) >= 1 && chunks[0].Title != "Test Page" {
		t.Errorf("chunk title = %q, want %q", chunks[0].Title, "Test Page")
	}
}

func TestFromHTMLEmpty(t *testing.T) {
	chunks, err := docextractor.FromHTML("", "http://example.com", 10000)
	if err != nil {
		t.Fatalf("FromHTML with empty HTML returned error: %v", err)
	}
	if len(chunks) == 0 {
		t.Fatal("expected at least one chunk for empty HTML (fallback to Overview)")
	}
	if chunks[0].Heading != "Overview" {
		t.Errorf("expected Overview heading, got %q", chunks[0].Heading)
	}
}

func TestFromHTMLInvalid(t *testing.T) {
	chunks, err := docextractor.FromHTML("</html><html><", "http://example.com", 10000)
	if err != nil {
		t.Fatalf("FromHTML with malformed HTML returned error: %v", err)
	}
	if len(chunks) == 0 {
		t.Fatal("expected at least one chunk from malformed HTML")
	}
}

func TestChunkByHeadings(t *testing.T) {
	html := `<html><body>
		<h1>First Section</h1>
		<p>Content of the first section goes here.</p>
		<h2>Sub Section</h2>
		<p>Sub section content with more detail.</p>
	</body></html>`

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		t.Fatalf("NewDocumentFromReader error: %v", err)
	}

	chunks := docextractor.ChunkByHeadings(doc, "http://example.com/page", 10000)
	if len(chunks) < 2 {
		t.Fatalf("expected at least 2 chunks from headings, got %d", len(chunks))
	}

	var headings []string
	for _, c := range chunks {
		headings = append(headings, c.Heading)
	}

	if headings[0] != "First Section" {
		t.Errorf("first chunk heading = %q, want %q", headings[0], "First Section")
	}
}

func TestChunkByHeadingsNoHeadings(t *testing.T) {
	html := `<html><body>
		<p>Just a paragraph with no headings.</p>
		<p>Another paragraph with more text content.</p>
	</body></html>`

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		t.Fatalf("NewDocumentFromReader error: %v", err)
	}

	chunks := docextractor.ChunkByHeadings(doc, "http://example.com/page", 10000)
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk for no headings, got %d", len(chunks))
	}

	if chunks[0].Heading != "Overview" {
		t.Errorf("heading = %q, want %q", chunks[0].Heading, "Overview")
	}
}
