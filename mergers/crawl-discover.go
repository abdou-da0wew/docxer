package mergers

import (
	"context"
	"fmt"

	"github.com/neowspack/docxer/core/config"
	doccrawler "github.com/neowspack/docxer/scopes/doc.crawler"
	docstorage "github.com/neowspack/docxer/scopes/doc.storage"
)

func CrawlDiscover(ctx context.Context, cfg *config.Config, store *docstorage.Store, siteID string, eventBus ...*doccrawler.EventBus) (int, error) {
	siteConfig, err := store.GetSite(siteID)
	if err != nil {
		return 0, fmt.Errorf("get site: %w", err)
	}

	crawler := doccrawler.NewCrawler(cfg)
	crawler.SetPageSaver(store)
	if len(eventBus) > 0 && eventBus[0] != nil {
		crawler.SetEventBus(eventBus[0])
	}

	urls, err := crawler.CrawlSite(ctx, siteConfig)
	if err != nil {
		return 0, fmt.Errorf("crawl site: %w", err)
	}

	return len(urls), nil
}

func CrawlDiscoverAll(ctx context.Context, cfg *config.Config, store *docstorage.Store, eventBus ...*doccrawler.EventBus) (map[string]int, error) {
	sites, err := store.ListSites()
	if err != nil {
		return nil, fmt.Errorf("list sites: %w", err)
	}

	crawler := doccrawler.NewCrawler(cfg)
	crawler.SetPageSaver(store)
	if len(eventBus) > 0 && eventBus[0] != nil {
		crawler.SetEventBus(eventBus[0])
	}

	results, err := crawler.CrawlAll(ctx, sites)
	if err != nil {
		return nil, fmt.Errorf("crawl all: %w", err)
	}

	counts := make(map[string]int, len(results))
	for id, urls := range results {
		counts[id] = len(urls)
	}
	return counts, nil
}
