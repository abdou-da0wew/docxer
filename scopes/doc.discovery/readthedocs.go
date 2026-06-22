package docdiscovery

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

func DiscoverRTDUrls(baseURL string, client *http.Client) ([]string, error) {
	baseURL = strings.TrimRight(baseURL, "/")

	sitemapURL := baseURL + "/sitemap.xml"
	urls, err := discoverSitemap(sitemapURL, client)
	if err == nil && len(urls) > 0 {
		var filtered []string
		for _, u := range urls {
			if strings.Contains(u, "/en/latest/") {
				filtered = append(filtered, u)
			}
		}
		if len(filtered) > 0 {
			log.Printf("RTD: found %d URLs from sitemap (filtered to /en/latest/)", len(filtered))
			return filtered, nil
		}
	}

	log.Printf("RTD: sitemap failed or empty, falling back to HTML crawl of %s/en/latest/", baseURL)
	urls, err = discoverHTML(baseURL+"/en/latest/", "/en/latest/", 3, client)
	if err != nil {
		return nil, fmt.Errorf("RTD discovery failed: %w", err)
	}

	var filtered []string
	for _, u := range urls {
		if strings.Contains(u, "/en/latest/") {
			filtered = append(filtered, u)
		}
	}

	log.Printf("RTD: found %d URLs (after filtering to /en/latest/)", len(filtered))
	return filtered, nil
}
