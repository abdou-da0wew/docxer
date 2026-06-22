package docdiscovery

import (
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type sitemapURL struct {
	Loc string `xml:"loc"`
}

type urlSet struct {
	URLs []sitemapURL `xml:"url"`
}

type sitemapIndex struct {
	Sitemaps []struct {
		Loc string `xml:"loc"`
	} `xml:"sitemap"`
}

var nonHTMLSuffixes = map[string]bool{
	".pdf": true, ".zip": true, ".gz": true, ".tgz": true, ".bz2": true,
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".svg": true,
	".ico": true, ".webp": true, ".bmp": true,
	".css": true, ".js": true, ".json": true, ".xml": true, ".yaml": true, ".yml": true,
	".woff": true, ".woff2": true, ".ttf": true, ".eot": true,
	".mp4": true, ".webm": true, ".ogg": true, ".mp3": true, ".wav": true,
}

func discoverSitemap(sitemapURL string, client *http.Client) ([]string, error) {
	resp, err := client.Get(sitemapURL)
	if err != nil {
		return nil, fmt.Errorf("fetch sitemap: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read sitemap: %w", err)
	}

	return parseSitemapBody(body)
}

func parseSitemapBody(body []byte) ([]string, error) {
	var si sitemapIndex
	if err := xml.Unmarshal(body, &si); err == nil && len(si.Sitemaps) > 0 {
		log.Printf("Sitemap index with %d sub-sitemaps", len(si.Sitemaps))
		var allURLs []string
		for _, s := range si.Sitemaps {
			allURLs = append(allURLs, s.Loc)
		}
		return allURLs, nil
	}

	var us urlSet
	if err := xml.Unmarshal(body, &us); err != nil {
		return nil, fmt.Errorf("parse sitemap xml: %w", err)
	}

	var urls []string
	for _, u := range us.URLs {
		if strings.TrimSpace(u.Loc) != "" {
			urls = append(urls, u.Loc)
		}
	}

	return urls, nil
}

func discoverHTML(baseURL, pagePath string, maxDepth int, client *http.Client) ([]string, error) {
	baseURL = strings.TrimRight(baseURL, "/")

	parsedBase, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base URL: %w", err)
	}
	baseHost := parsedBase.Host

	if maxDepth <= 0 {
		maxDepth = 3
	}
	maxPages := 500

	log.Printf("HTML crawl: %s (depth=%d, max=%d, path=%q)", baseURL, maxDepth, maxPages, pagePath)

	visited := make(map[string]bool)
	allURLs := make([]string, 0, maxPages)
	queue := []string{baseURL}
	visited[baseURL] = true

	for depth := 0; depth < maxDepth && len(queue) > 0 && len(allURLs) < maxPages; depth++ {
		var nextQueue []string

		for _, pageURL := range queue {
			if len(allURLs) >= maxPages {
				break
			}

			code, html, err := fetchPage(pageURL, client)
			if err != nil || code != 200 || html == "" {
				if err != nil {
					log.Printf("  [depth %d] SKIP %s: %v", depth, pageURL, err)
				}
				continue
			}

			allURLs = append(allURLs, pageURL)

			doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
			if err != nil {
				continue
			}

			doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
				if len(allURLs)+len(nextQueue) >= maxPages {
					return
				}

				href, exists := s.Attr("href")
				if !exists || href == "" {
					return
				}

				if strings.HasPrefix(href, "#") || strings.HasPrefix(href, "javascript:") || strings.HasPrefix(href, "mailto:") {
					return
				}

				absURL := resolveURL(pageURL, href)
				if absURL == "" {
					return
				}

				parsed, err := url.Parse(absURL)
				if err != nil {
					return
				}

				if parsed.Host != baseHost {
					return
				}

				ext := strings.ToLower(path.Ext(parsed.Path))
				if nonHTMLSuffixes[ext] {
					return
				}

				if pagePath != "" && !strings.HasPrefix(parsed.Path, pagePath) {
					return
				}

				key := strings.TrimRight(absURL, "/")
				if !visited[key] {
					visited[key] = true
					nextQueue = append(nextQueue, absURL)
				}
			})
		}

		queue = nextQueue
		log.Printf("  [depth %d] discovered %d URLs (total %d, queued %d)", depth, len(allURLs), len(allURLs), len(queue))
	}

	log.Printf("HTML crawl complete: %d pages from %s", len(allURLs), baseURL)
	return allURLs, nil
}

func fetchPage(pageURL string, client *http.Client) (int, string, error) {
	req, err := http.NewRequest("GET", pageURL, nil)
	if err != nil {
		return 0, "", fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("User-Agent", "NeowsPack-DocIndexer/2.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")

	resp, err := client.Do(req)
	if err != nil {
		return 0, "", fmt.Errorf("fetch: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, "", fmt.Errorf("status %d", resp.StatusCode)
	}

	contentType := resp.Header.Get("Content-Type")
	if contentType != "" && !strings.HasPrefix(contentType, "text/html") && !strings.HasPrefix(contentType, "text/plain") {
		return 0, "", fmt.Errorf("skipped non-HTML content: %s", contentType)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, "", fmt.Errorf("read body: %w", err)
	}

	return resp.StatusCode, string(body), nil
}

func resolveURL(base, href string) string {
	baseURL, err := url.Parse(base)
	if err != nil {
		return ""
	}
	abs, err := baseURL.Parse(href)
	if err != nil {
		return ""
	}
	abs.Fragment = ""
	return abs.String()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
