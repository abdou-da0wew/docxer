package docdiscovery

import (
	"fmt"
	"log"
	"net/http"
	"regexp"

	"github.com/neowspack/docxer/core/types"
)

func DiscoverURLs(cfg *types.SiteConfig, client *http.Client) ([]string, error) {
	method := cfg.DiscoverMethod
	if method == "" {
		if cfg.SitemapURL != "" {
			method = "sitemap"
		} else {
			return nil, fmt.Errorf("no discover_method set")
		}
	}

	log.Printf("Discovery method: %s for %s", method, cfg.BaseURL)

	var urls []string
	var err error

	switch method {
	case "sitemap":
		urls, err = discoverSitemap(cfg.SitemapURL, client)
	case "html":
		urls, err = discoverHTML(cfg.BaseURL, cfg.PagePath, cfg.MaxDepth, client)
	case "readthedocs":
		urls, err = DiscoverRTDUrls(cfg.BaseURL, client)
	case "docusaurus":
		urls, err = DiscoverDocusaurusUrls(cfg.BaseURL, client)
	case "gitbook":
		urls, err = DiscoverGitBookUrls(cfg.BaseURL, client)
	case "mkdocs":
		urls, err = DiscoverMkDocsUrls(cfg.BaseURL, client)
	default:
		return nil, fmt.Errorf("unknown discover_method: %s", method)
	}

	if err != nil {
		return nil, err
	}

	if cfg.URLFilter != "" {
		re, err := regexp.Compile(cfg.URLFilter)
		if err != nil {
			return nil, fmt.Errorf("invalid url_filter regex %q: %w", cfg.URLFilter, err)
		}
		filtered := make([]string, 0, len(urls))
		for _, u := range urls {
			if re.MatchString(u) {
				filtered = append(filtered, u)
			}
		}
		log.Printf("URL filter applied: %d -> %d URLs", len(urls), len(filtered))
		urls = filtered
	}

	return urls, nil
}
