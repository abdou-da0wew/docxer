//go:build unit

package unit

import (
	"testing"

	"github.com/neowspack/docxer/pkg/crawler"
)

func TestPkgCrawlerNew(t *testing.T) {
	c := crawler.New(2, 200)
	if c == nil {
		t.Fatal("New returned nil")
	}
}

func TestNewCrawlerDefaults(t *testing.T) {
	c := crawler.New(0, 0)
	if c == nil {
		t.Fatal("New with zero values returned nil")
	}
}
