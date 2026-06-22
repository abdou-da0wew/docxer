//go:build unit

package unit

import (
	"testing"

	"github.com/neowspack/docxer/pkg/crawler"
	"github.com/neowspack/docxer/pkg/types"
)

func TestCrawlerFetchPageError(t *testing.T) {
	c := crawler.New(1, 0)
	_, _, err := c.FetchPage("")
	if err == nil {
		t.Error("FetchPage should return error for empty URL")
	}
}

func TestCrawlerDiscoverURLsError(t *testing.T) {
	c := crawler.New(1, 0)
	cfg := &types.SiteConfig{}
	_, err := c.DiscoverURLs(cfg)
	if err == nil {
		t.Error("DiscoverURLs should return error for empty config")
	}
}
