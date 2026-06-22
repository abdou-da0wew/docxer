//go:build unit

package unit

import (
	"errors"
	"testing"

	"github.com/neowspack/docxer/pkg/crawler"
)

func TestCrawlerConstruction(t *testing.T) {
	c := crawler.New(3, 100)
	if c == nil {
		t.Fatal("New returned nil")
	}
}

func TestCrawlResult(t *testing.T) {
	r := crawler.CrawlResult{
		URL:    "https://example.com",
		Status: 200,
		HTML:   "<html></html>",
		Error:  nil,
	}
	if r.URL != "https://example.com" {
		t.Errorf("URL: got %q, want %q", r.URL, "https://example.com")
	}
	if r.Status != 200 {
		t.Errorf("Status: got %d, want %d", r.Status, 200)
	}
	if r.HTML != "<html></html>" {
		t.Errorf("HTML: got %q, want %q", r.HTML, "<html></html>")
	}
	if r.Error != nil {
		t.Errorf("Error: got %v, want nil", r.Error)
	}

	r2 := crawler.CrawlResult{
		URL:   "https://error.com",
		Error: errors.New("test error"),
	}
	if r2.Error == nil {
		t.Error("expected non-nil error")
	}
}
