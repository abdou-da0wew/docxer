package mergers

import (
	"fmt"
	"time"

	"github.com/neowspack/docxer/core/types"
	doccrawler "github.com/neowspack/docxer/scopes/doc.crawler"
	docindexer "github.com/neowspack/docxer/scopes/doc.indexer"
	docstorage "github.com/neowspack/docxer/scopes/doc.storage"
)

func IndexSite(siteID string, store *docstorage.Store, eventBus ...*doccrawler.EventBus) (*types.SiteIndex, error) {
	var bus *doccrawler.EventBus
	if len(eventBus) > 0 && eventBus[0] != nil {
		bus = eventBus[0]
	}

	index, err := store.ProcessPages(siteID)
	if err != nil {
		if bus != nil {
			bus.Publish(doccrawler.CrawlEvent{
				Type:      doccrawler.EventIndexError,
				SiteID:    siteID,
				Error:     err.Error(),
				Timestamp: time.Now(),
			})
		}
		return nil, fmt.Errorf("process pages: %w", err)
	}

	if bus != nil {
		site, _ := store.GetSite(siteID)
		siteName := siteID
		if site != nil {
			siteName = site.Name
		}
		bus.Publish(doccrawler.CrawlEvent{
			Type:       doccrawler.EventIndexStart,
			SiteID:     siteID,
			SiteName:   siteName,
			Progress:   0,
			PagesDone:  0,
			PagesTotal: index.Pages,
			Chunks:     index.TotalChunks,
			Timestamp:  time.Now(),
		})
	}

	tfidf := docindexer.BuildTFIDF(index.Chunks)
	index.TFIDF = *tfidf
	index.Norms = docindexer.PrecomputeNorms(tfidf)

	if err := store.SaveIndex(siteID, index); err != nil {
		if bus != nil {
			bus.Publish(doccrawler.CrawlEvent{
				Type:      doccrawler.EventIndexError,
				SiteID:    siteID,
				Error:     err.Error(),
				Timestamp: time.Now(),
			})
		}
		return nil, fmt.Errorf("save index: %w", err)
	}

	if bus != nil {
		site, _ := store.GetSite(siteID)
		siteName := siteID
		if site != nil {
			siteName = site.Name
		}
		bus.Publish(doccrawler.CrawlEvent{
			Type:       doccrawler.EventIndexComplete,
			SiteID:     siteID,
			SiteName:   siteName,
			Progress:   1.0,
			PagesDone:  index.Pages,
			Chunks:     index.TotalChunks,
			Timestamp:  time.Now(),
		})
	}

	return index, nil
}
