package docdiscovery

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

func DiscoverDocusaurusUrls(baseURL string, client *http.Client) ([]string, error) {
	baseURL = strings.TrimRight(baseURL, "/")

	sitemapURL := baseURL + "/sitemap.xml"
	urls, err := discoverSitemap(sitemapURL, client)
	if err == nil && len(urls) > 0 {
		urls = normalizeDocusaurusURLs(urls)
		log.Printf("Docusaurus: found %d URLs from sitemap", len(urls))
		return urls, nil
	}

	log.Printf("Docusaurus: sitemap failed or empty, falling back to HTML crawl of %s/docs/", baseURL)
	urls, err = discoverHTML(baseURL+"/docs/", "/docs/", 3, client)
	if err != nil {
		return nil, fmt.Errorf("Docusaurus discovery failed: %w", err)
	}

	urls = normalizeDocusaurusURLs(urls)
	log.Printf("Docusaurus: found %d URLs", len(urls))
	return urls, nil
}

func normalizeDocusaurusURLs(urls []string) []string {
	seen := make(map[string]bool)
	var result []string

	for _, u := range urls {
		u = strings.TrimSuffix(u, "/")

		if !strings.HasSuffix(u, ".html") {
			u += ".html"
		}

		if seen[u] {
			continue
		}
		seen[u] = true
		result = append(result, u)
	}

	return result
}
