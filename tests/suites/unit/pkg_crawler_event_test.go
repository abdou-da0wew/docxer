//go:build unit

package unit

import (
	"testing"

	"github.com/neowspack/docxer/pkg/crawler"
	"github.com/neowspack/docxer/pkg/types"
)

func TestCrawlerDiscoveryMethods(t *testing.T) {
	c := crawler.New(1, 0)
	cfg := &types.SiteConfig{DiscoverMethod: "invalid_method"}
	_, err := c.DiscoverURLs(cfg)
	if err == nil {
		t.Error("expected error for invalid discover method")
	}
}

func TestCrawlerConcurrencyAndDelay(t *testing.T) {
	c := crawler.New(5, 300)
	if c == nil {
		t.Fatal("New returned nil")
	}
}
