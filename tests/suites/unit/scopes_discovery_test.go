//go:build unit

package unit

import (
	"net/http"
	"testing"

	coretypes "github.com/neowspack/docxer/core/types"
	"github.com/neowspack/docxer/scopes/doc.discovery"
)

func TestDiscoveryDiscoverURLsInvalidSite(t *testing.T) {
	cfg := &coretypes.SiteConfig{
		BaseURL:        "https://example.com",
		DiscoverMethod: "nonexistent",
	}
	_, err := docdiscovery.DiscoverURLs(cfg, &http.Client{})
	if err == nil {
		t.Error("expected error for unknown discover method")
	}
}

func TestDiscoveryDiscoverURLsEmptyConfig(t *testing.T) {
	cfg := &coretypes.SiteConfig{}
	_, err := docdiscovery.DiscoverURLs(cfg, &http.Client{})
	if err == nil {
		t.Error("expected error for empty config with no discover method")
	}
}
