package flows

import (
	"context"
	"fmt"

	"github.com/neowspack/docxer/core/config"
	"github.com/neowspack/docxer/core/types"
	"github.com/neowspack/docxer/mergers"
	docstorage "github.com/neowspack/docxer/scopes/doc.storage"
)

func FullWorkflow(ctx context.Context, cfg *config.Config, store *docstorage.Store, siteConfig *types.SiteConfig) error {
	if _, err := mergers.CrawlDiscover(ctx, cfg, store, siteConfig.ID); err != nil {
		return fmt.Errorf("crawl failed: %w", err)
	}

	if _, err := mergers.IndexSite(siteConfig.ID, store); err != nil {
		return fmt.Errorf("index failed: %w", err)
	}

	return nil
}
