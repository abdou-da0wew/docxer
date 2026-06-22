package docdiscovery

import (
	"compress/gzip"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

func DiscoverMkDocsUrls(baseURL string, client *http.Client) ([]string, error) {
	baseURL = strings.TrimRight(baseURL, "/")

	sitemapCandidates := []string{
		baseURL + "/sitemap.xml",
		baseURL + "/sitemap.xml.gz",
	}

	for _, sitemapURL := range sitemapCandidates {
		var urls []string
		var err error

		if strings.HasSuffix(sitemapURL, ".gz") {
			urls, err = discoverSitemapGz(sitemapURL, client)
		} else {
			urls, err = discoverSitemap(sitemapURL, client)
		}

		if err == nil && len(urls) > 0 {
			log.Printf("MkDocs: found %d URLs from sitemap %s", len(urls), sitemapURL)
			return urls, nil
		}
	}

	log.Printf("MkDocs: sitemap not found, falling back to HTML crawl of %s with depth 3", baseURL)
	urls, err := discoverHTML(baseURL, "", 3, client)
	if err != nil {
		return nil, fmt.Errorf("MkDocs discovery failed: %w", err)
	}

	var filtered []string
	for _, u := range urls {
		if strings.HasSuffix(u, ".html") || strings.HasSuffix(u, "/") {
			filtered = append(filtered, u)
		}
	}

	log.Printf("MkDocs: found %d URLs (filtered to .html and / paths)", len(filtered))
	return filtered, nil
}

func discoverSitemapGz(sitemapURL string, client *http.Client) ([]string, error) {
	req, err := http.NewRequest("GET", sitemapURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "NeowsPack-DocIndexer/2.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch gz sitemap: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	gzReader, err := gzip.NewReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("gzip reader: %w", err)
	}
	defer gzReader.Close()

	body, err := io.ReadAll(gzReader)
	if err != nil {
		return nil, fmt.Errorf("read gz sitemap: %w", err)
	}

	return parseSitemapBody(body)
}
