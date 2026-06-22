package mergers

import (
	"github.com/neowspack/docxer/core/types"
	"github.com/neowspack/docxer/scopes/doc.indexer"
	"github.com/neowspack/docxer/scopes/doc.searcher"
	"github.com/neowspack/docxer/scopes/doc.storage"
)

// SearchSite searches a single site's index.
func SearchSite(siteID, query string, topN int, store *docstorage.Store) ([]types.SearchResult, error) {
	index, err := store.LoadIndex(siteID)
	if err != nil {
		return nil, err
	}
	if index == nil {
		return nil, nil
	}

	return docsearcher.Search(index, query, topN), nil
}

// SearchAll searches across all indexed sites.
func SearchAll(query string, topN int, store *docstorage.Store) ([]types.SearchResult, error) {
	sites, err := store.ListSites()
	if err != nil {
		return nil, err
	}

	indexes := make(map[string]*types.SiteIndex)
	for _, site := range sites {
		idx, err := store.LoadIndex(site.ID)
		if err != nil {
			continue
		}
		if idx != nil {
			indexes[site.ID] = idx
		}
	}

	return docsearcher.SearchAll(indexes, query, topN), nil
}

// SearchGlobal performs a cross-site search using the global index with global IDF scoring.
func SearchGlobal(query string, topN int, store *docstorage.Store) ([]types.SearchResult, error) {
	gi := docindexer.NewGlobalIndex(store)
	if err := gi.LoadAll(); err != nil {
		return nil, err
	}
	if err := gi.Rebuild(); err != nil {
		return nil, err
	}
	return gi.Search(types.SearchQuery{Text: query}, topN)
}
