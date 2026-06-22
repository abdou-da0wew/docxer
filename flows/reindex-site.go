package flows

import (
	"time"

	"github.com/neowspack/docxer/mergers"
	doccrawler "github.com/neowspack/docxer/scopes/doc.crawler"
	docstorage "github.com/neowspack/docxer/scopes/doc.storage"
)

type ReindexOptions struct {
	EventBus *doccrawler.EventBus
}

func ReindexSite(siteID string, store *docstorage.Store, opts *ReindexOptions) error {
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

	return nil
}

func ReindexAll(store *docstorage.Store, opts *ReindexOptions) error {
	var bus *doccrawler.EventBus
	if opts != nil {
		bus = opts.EventBus
	}

	sites, err := store.ListSites()
	if err != nil {
		return err
	}

	for _, site := range sites {
		_, err := mergers.IndexSite(site.ID, store, bus)
		if err != nil {
			continue
		}
	}

	return nil
}
