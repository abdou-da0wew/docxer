//go:build integration

package integration

import (
	"strings"
	"testing"

	"github.com/neowspack/docxer/scopes/doc.extractor"
)

func TestIntegrationExtractFromHTML(t *testing.T) {
	html := `<!DOCTYPE html>
<html><head><title>Test Document</title></head>
<body>
<h1>Introduction</h1>
<p>This is the introduction paragraph.</p>
<h2>Details</h2>
<p>Here are the detailed contents.</p>
</body></html>`

	chunks, err := docextractor.FromHTML(html, "https://example.com/doc", 5000)
	if err != nil {
		t.Fatalf("FromHTML failed: %v", err)
	}

	if len(chunks) == 0 {
		t.Fatal("expected at least 1 chunk")
	}

	foundIntro := false
	foundDetails := false
	for _, c := range chunks {
		if strings.Contains(c.Content, "introduction paragraph") {
			foundIntro = true
		}
		if strings.Contains(c.Content, "detailed contents") {
			foundDetails = true
		}
	}
	if !foundIntro {
		t.Error("expected intro content in chunks")
	}
	if !foundDetails {
		t.Error("expected details content in chunks")
	}
}

func TestIntegrationExtractFromHTMLCodeBlocks(t *testing.T) {
	html := `<!DOCTYPE html>
<html><head><title>Code Example</title></head>
<body>
<h1>Code Block</h1>
<pre><code>package main
import "fmt"
func main() { fmt.Println("hello") }</code></pre>
</body></html>`

	chunks, err := docextractor.FromHTML(html, "https://example.com/code", 5000)
	if err != nil {
		t.Fatalf("FromHTML failed: %v", err)
	}

	if len(chunks) == 0 {
		t.Fatal("expected at least 1 chunk")
	}

	codeFound := false
	for _, c := range chunks {
		if strings.Contains(c.Content, "package main") {
			codeFound = true
			break
		}
	}
	if !codeFound {
		t.Error("expected code block content to be preserved in chunks")
	}
}

func TestIntegrationExtractFromHTMLTables(t *testing.T) {
	html := `<!DOCTYPE html>
<html><head><title>Table Test</title></head>
<body>
<h1>Data Table</h1>
<table>
<tr><th>Name</th><th>Value</th></tr>
<tr><td>Alpha</td><td>100</td></tr>
<tr><td>Beta</td><td>200</td></tr>
</table>
</body></html>`

	chunks, err := docextractor.FromHTML(html, "https://example.com/table", 5000)
	if err != nil {
		t.Fatalf("FromHTML failed: %v", err)
	}

	if len(chunks) == 0 {
		t.Fatal("expected at least 1 chunk")
	}

	tableContent := ""
	for _, c := range chunks {
		tableContent += c.Content + " "
	}
	if !strings.Contains(tableContent, "Alpha") || !strings.Contains(tableContent, "Beta") {
		t.Error("expected table cell content in extracted chunks")
	}
}

func TestIntegrationExtractFromHTMLNavigation(t *testing.T) {
	html := `<!DOCTYPE html>
<html><head><title>Nav Test</title></head>
<body>
<nav><a href="/home">Home</a><a href="/about">About</a></nav>
<footer>Copyright 2026</footer>
<h1>Main Content</h1>
<p>This is the real content.</p>
</body></html>`

	chunks, err := docextractor.FromHTML(html, "https://example.com/nav", 5000)
	if err != nil {
		t.Fatalf("FromHTML failed: %v", err)
	}

	if len(chunks) == 0 {
		t.Fatal("expected at least 1 chunk")
	}

	for _, c := range chunks {
		if strings.Contains(c.Content, "Copyright") {
			t.Errorf("footer content should not appear in chunks, found in %q", c.ID)
		}
	}
}

func TestIntegrationExtractFromHTMLUnicode(t *testing.T) {
	html := `<!DOCTYPE html>
<html><head><title>Unicode Page</title></head>
<body>
<h1>ユニコード</h1>
<p>これは日本語のコンテンツです。</p>
<h2>عربي</h2>
<p>هذا محتوى باللغة العربية.</p>
</body></html>`

	chunks, err := docextractor.FromHTML(html, "https://example.com/unicode", 5000)
	if err != nil {
		t.Fatalf("FromHTML failed: %v", err)
	}
	if len(chunks) == 0 {
		t.Fatal("expected at least 1 chunk")
	}

	japaneseFound := false
	arabicFound := false
	for _, c := range chunks {
		if strings.Contains(c.Content, "日本語") {
			japaneseFound = true
		}
		if strings.Contains(c.Content, "العربية") {
			arabicFound = true
		}
	}
	if !japaneseFound {
		t.Error("expected Japanese content to be preserved")
	}
	if !arabicFound {
		t.Error("expected Arabic content to be preserved")
	}
}

func TestIntegrationExtractChunkByHeadingsMaxSize(t *testing.T) {
	html := `<!DOCTYPE html>
<html><head><title>Max Size Test</title></head>
<body>
<h1>Section One</h1>
<p>Content for section one with enough words to create a meaningful chunk.</p>
<h2>Section Two</h2>
<p>Content for section two with different words here.</p>
</body></html>`

	chunks, err := docextractor.FromHTML(html, "https://example.com/maxsize", 100)
	if err != nil {
		t.Fatalf("FromHTML with maxChunkSize failed: %v", err)
	}
	if len(chunks) == 0 {
		t.Fatal("expected at least 1 chunk")
	}
}

func TestIntegrationExtractSanitize(t *testing.T) {
	html := `<!DOCTYPE html>
<html><head><title>Sanitize Test</title></head>
<body>
<h1>Hello World</h1>
<p>Some content here.</p>
</body></html>`

	chunks, err := docextractor.FromHTML(html, "https://example.com/sanitize/test", 5000)
	if err != nil {
		t.Fatalf("FromHTML failed: %v", err)
	}
	if len(chunks) == 0 {
		t.Fatal("expected at least 1 chunk")
	}

	for _, c := range chunks {
		if strings.Contains(c.ID, "https://") {
			t.Errorf("chunk ID should not contain 'https://', got %q", c.ID)
		}
		if strings.Contains(c.ID, " ") {
			t.Errorf("chunk ID should not contain spaces, got %q", c.ID)
		}
		if strings.Contains(c.ID, "/") {
			t.Errorf("chunk ID should not contain '/', got %q", c.ID)
		}
	}
}

func TestIntegrationExtractEmptyInput(t *testing.T) {
	chunks, err := docextractor.FromHTML("", "https://example.com/empty", 5000)
	if err != nil {
		t.Fatal("FromHTML with empty input should not return error")
	}
	if len(chunks) == 0 {
		t.Fatal("expected at least 1 chunk even for empty HTML")
	}
	if chunks[0].Heading != "Overview" {
		t.Errorf("expected heading 'Overview' for empty HTML, got %q", chunks[0].Heading)
	}
}
