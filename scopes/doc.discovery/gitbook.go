package docdiscovery

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

func DiscoverGitBookUrls(baseURL string, client *http.Client) ([]string, error) {
	baseURL = strings.TrimRight(baseURL, "/")

	manifestPaths := []string{
		baseURL + "/gitbook-manifest.json",
		baseURL + "/manifest.json",
	}

	for _, manifestURL := range manifestPaths {
		urls, err := tryGitBookManifest(manifestURL, baseURL, client)
		if err == nil && len(urls) > 0 {
			log.Printf("GitBook: found %d URLs from manifest %s", len(urls), manifestURL)
			return urls, nil
		}
	}

	log.Printf("GitBook: no manifest found, falling back to HTML crawl of %s", baseURL)
	urls, err := discoverHTML(baseURL, "", 3, client)
	if err != nil {
		return nil, fmt.Errorf("GitBook discovery failed: %w", err)
	}

	log.Printf("GitBook: found %d URLs from HTML crawl", len(urls))
	return urls, nil
}

func tryGitBookManifest(manifestURL, baseURL string, client *http.Client) ([]string, error) {
	req, err := http.NewRequest("GET", manifestURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "NeowsPack-DocIndexer/2.0")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return parseGitBookManifest(body, baseURL)
}

func parseGitBookManifest(body []byte, baseURL string) ([]string, error) {
	var raw interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}

	var slugs []string

	switch v := raw.(type) {
	case []interface{}:
		for _, item := range v {
			if m, ok := item.(map[string]interface{}); ok {
				if slug, ok := m["path"].(string); ok && slug != "" {
					slugs = append(slugs, slug)
				} else if slug, ok := m["url"].(string); ok && slug != "" {
					slugs = append(slugs, slug)
				}
			}
		}
	case map[string]interface{}:
		if pages, ok := v["pages"].([]interface{}); ok {
			for _, item := range pages {
				if m, ok := item.(map[string]interface{}); ok {
					if slug, ok := m["path"].(string); ok && slug != "" {
						slugs = append(slugs, slug)
					} else if slug, ok := m["url"].(string); ok && slug != "" {
						slugs = append(slugs, slug)
					}
				}
			}
		} else if structure, ok := v["structure"].([]interface{}); ok {
			for _, item := range structure {
				if m, ok := item.(map[string]interface{}); ok {
					if slug, ok := m["path"].(string); ok && slug != "" {
						slugs = append(slugs, slug)
					} else if slug, ok := m["url"].(string); ok && slug != "" {
						slugs = append(slugs, slug)
					}
				}
			}
		}
	}

	if len(slugs) == 0 {
		return nil, fmt.Errorf("no slugs found in manifest")
	}

	seen := make(map[string]bool)
	var urls []string
	for _, slug := range slugs {
		fullURL := baseURL + "/" + strings.Trim(slug, "/")
		if seen[fullURL] {
			continue
		}
		seen[fullURL] = true
		urls = append(urls, fullURL)
	}

	return urls, nil
}
