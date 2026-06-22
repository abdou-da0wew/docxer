package flows

import (
	"context"
	"time"

	"github.com/neowspack/docxer/core/config"
	"github.com/neowspack/docxer/mergers"
	doccrawler "github.com/neowspack/docxer/scopes/doc.crawler"
	docstorage "github.com/neowspack/docxer/scopes/doc.storage"
)

type CrawlSiteOptions struct {
	EventBus *doccrawler.EventBus
}

func CrawlSite(ctx context.Context, cfg *config.Config, store *docstorage.Store, siteID string, opts *CrawlSiteOptions) error {
	var bus *doccrawler.EventBus
	if opts != nil {
		bus = opts.EventBus
	}

	site, err := store.GetSite(siteID)
	if err != nil {
		return err
	}

	if bus != nil {
		bus.Publish(doccrawler.CrawlEvent{
			Type:      doccrawler.EventCrawlStart,
			SiteID:    siteID,
			SiteName:  site.Name,
			Timestamp: time.Now(),
		})
	}

	pagesCrawled, err := mergers.CrawlDiscover(ctx, cfg, store, siteID, bus)
	if err != nil {
		if bus != nil {
			bus.Publish(doccrawler.CrawlEvent{
				Type:      doccrawler.EventCrawlError,
				SiteID:    siteID,
				SiteName:  site.Name,
				Error:     err.Error(),
				Timestamp: time.Now(),
			})
		}
		return err
	}

	if bus != nil {
		bus.Publish(doccrawler.CrawlEvent{
			Type:      doccrawler.EventIndexStart,
			SiteID:    siteID,
			SiteName:  site.Name,
			Progress:  0,
			Timestamp: time.Now(),
		})
	}

	_, err = mergers.IndexSite(siteID, store, bus)
	if err != nil {
		if bus != nil {
			bus.Publish(doccrawler.CrawlEvent{
				Type:      doccrawler.EventIndexError,
				SiteID:    siteID,
				SiteName:  site.Name,
				Error:     err.Error(),
				Timestamp: time.Now(),
			})
		}
		return err
	}

	_ = pagesCrawled
	return nil
}

func CrawlAll(ctx context.Context, cfg *config.Config, store *docstorage.Store, opts *CrawlSiteOptions) error {
	var bus *doccrawler.EventBus
	if opts != nil {
		bus = opts.EventBus
	}

	results, err := mergers.CrawlDiscoverAll(ctx, cfg, store, bus)
	if err != nil {
		return err
	}

	for siteID := range results {
		site, err := store.GetSite(siteID)
		if err != nil {
			continue
		}

		if bus != nil {
			bus.Publish(doccrawler.CrawlEvent{
				Type:      doccrawler.EventIndexStart,
				SiteID:    siteID,
				SiteName:  site.Name,
				Timestamp: time.Now(),
			})
		}

		_, err = mergers.IndexSite(siteID, store, bus)
		if err != nil {
			continue
		}
	}

	return nil
}
