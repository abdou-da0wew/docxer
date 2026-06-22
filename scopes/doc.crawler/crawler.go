package doccrawler

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/neowspack/docxer/core/config"
	"github.com/neowspack/docxer/core/types"
)

// SiteProvider provides site configuration for the crawler.
type SiteProvider interface {
	GetSite(id string) (*types.SiteConfig, error)
	ListSites() ([]*types.SiteConfig, error)
}

// PageSaver saves crawled pages.
type PageSaver interface {
	SavePage(siteID string, page *types.Page) error
}

var nonHTMLSuffixes = map[string]bool{
	".pdf": true, ".zip": true, ".gz": true, ".tgz": true, ".bz2": true,
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".svg": true,
	".ico": true, ".webp": true, ".bmp": true,
	".css": true, ".js": true, ".json": true, ".xml": true, ".yaml": true, ".yml": true,
	".woff": true, ".woff2": true, ".ttf": true, ".eot": true,
	".mp4": true, ".webm": true, ".ogg": true, ".mp3": true, ".wav": true,
}

type SitemapURL struct {
	Loc string `xml:"loc"`
}

type UrlSet struct {
	URLs []SitemapURL `xml:"url"`
}

type SitemapIndex struct {
	Sitemaps []struct {
		Loc string `xml:"loc"`
	} `xml:"sitemap"`
}

type CrawlResult struct {
	URL    string
	Status int
	HTML   string
	Error  error
}

type Crawler struct {
	config      *config.Config
	client      *http.Client
	siteProv    SiteProvider
	pageSaver   PageSaver
	userAgents  []string
	agentIndex  int
	robotsCache map[string]*RobotsChecker
	limiters    map[string]*RateLimiter
	mu          sync.Mutex
	concurrency int
	delayMs     int
	eventBus    *EventBus
}

func NewCrawler(cfg *config.Config) *Crawler {
	agents := make([]string, len(DefaultUserAgents))
	copy(agents, DefaultUserAgents)

	return &Crawler{
		client: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				IdleConnTimeout:     90 * time.Second,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		},
		config:      cfg,
		concurrency: DefaultConcurrency,
		delayMs:     DefaultRequestDelayMs,
		userAgents:  agents,
		robotsCache: make(map[string]*RobotsChecker),
		limiters:    make(map[string]*RateLimiter),
	}
}

func (c *Crawler) SetSiteProvider(sp SiteProvider) {
	c.siteProv = sp
}

func (c *Crawler) SetPageSaver(ps PageSaver) {
	c.pageSaver = ps
}

func (c *Crawler) SetEventBus(bus *EventBus) {
	c.eventBus = bus
}

func (c *Crawler) CrawlSite(ctx context.Context, cfg *types.SiteConfig) ([]string, error) {
	urls, err := c.DiscoverURLs(ctx, cfg)
	if err != nil {
		c.emitEvent(EventCrawlError, cfg.ID, cfg.Name, "", 0, 0, 0, 0, err.Error())
		return nil, fmt.Errorf("discover urls for %s: %w", cfg.ID, err)
	}

	base := strings.TrimRight(cfg.BaseURL, "/")
	log.Printf("Crawling site %s (%s) - %d URLs", cfg.ID, cfg.Name, len(urls))

	c.emitEvent(EventCrawlStart, cfg.ID, cfg.Name, "", 0, 0, len(urls), 0, "")

	results := c.crawlURLs(urls, cfg.ID, cfg.Name)

	var saved []string
	for _, r := range results {
		if r.Error != nil || r.Status != 200 {
			continue
		}

		title := extractTitle(r.HTML)
		relURL := strings.TrimPrefix(r.URL, base)
		category, subcategory := classifyURL(relURL)

		page := &types.Page{
			URL:       r.URL,
			Title:     title,
			Content:   r.HTML,
			CrawledAt: time.Now(),
		}
		if category != "" {
			page.Category = category
		}
		if subcategory != "" {
			page.Subcategory = subcategory
		}

		if c.pageSaver != nil {
			if err := c.pageSaver.SavePage(cfg.ID, page); err != nil {
				log.Printf("  SAVE FAILED %s: %v", r.URL, err)
				continue
			}
		}
		saved = append(saved, r.URL)
	}

	log.Printf("Site %s: saved %d/%d pages", cfg.ID, len(saved), len(results))

	if len(saved) > 0 || len(results) == 0 {
		c.emitEvent(EventCrawlComplete, cfg.ID, cfg.Name, "", 1.0, len(saved), len(urls), 0, "")
	}
	return saved, nil
}

func (c *Crawler) CrawlAll(ctx context.Context, sites []*types.SiteConfig) (map[string][]string, error) {
	result := make(map[string][]string)
	for _, site := range sites {
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		default:
		}
		saved, err := c.CrawlSite(ctx, site)
		if err != nil {
			log.Printf("Crawl site %s (%s) failed: %v", site.ID, site.Name, err)
			continue
		}
		result[site.ID] = saved
	}
	return result, nil
}

func extractTitle(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(doc.Find("title").First().Text())
}

func classifyURL(relPath string) (category, subcategory string) {
	relPath = strings.Trim(relPath, "/")
	parts := strings.SplitN(relPath, "/", 3)
	if len(parts) >= 2 {
		return parts[0], parts[1]
	}
	if len(parts) == 1 {
		return parts[0], ""
	}
	return "", ""
}

func (c *Crawler) crawlURLs(urls []string, siteID, siteName string) []CrawlResult {
	var (
		mu      sync.Mutex
		results []CrawlResult
		wg      sync.WaitGroup
		sem     = make(chan struct{}, c.concurrency)
	)

	ticker := time.NewTicker(time.Duration(c.delayMs) * time.Millisecond)
	defer ticker.Stop()

	total := len(urls)

	for i, u := range urls {
		wg.Add(1)
		sem <- struct{}{}

		go func(idx int, pageURL string) {
			defer wg.Done()
			defer func() { <-sem }()

			<-ticker.C

			log.Printf("[%d/%d] %s", idx+1, total, pageURL)
			c.emitEvent(EventCrawlProgress, siteID, siteName, pageURL, float64(idx+1)/float64(total), idx+1, total, 0, "")
			status, html, err := c.FetchPage(pageURL)

			mu.Lock()
			results = append(results, CrawlResult{
				URL:    pageURL,
				Status: status,
				HTML:   html,
				Error:  err,
			})
			mu.Unlock()

			if err != nil {
				log.Printf("  FAILED: %v", err)
			}
		}(i, u)
	}

	wg.Wait()
	return results
}

func IsNonHTMLFile(filePath string) bool {
	ext := strings.ToLower(path.Ext(filePath))
	return nonHTMLSuffixes[ext]
}

func (c *Crawler) DiscoverURLs(ctx context.Context, cfg *types.SiteConfig) ([]string, error) {
	method := cfg.DiscoverMethod
	if method == "" {
		if cfg.SitemapURL != "" {
			method = "sitemap"
		} else if strings.Contains(cfg.BaseURL, "github.com") {
			method = "github_wiki"
		} else if cfg.BaseURL != "" {
			method = "mediawiki"
		} else {
			return nil, fmt.Errorf("no discovery method available: set sitemap_url or discover_method")
		}
	}

	pagePath := cfg.PagePath
	if pagePath == "" {
		pagePath = "/w/"
	}

	var urls []string
	var err error

	switch method {
	case "sitemap":
		urls, err = c.discoverSitemap(cfg.SitemapURL)
	case "mediawiki":
		urls, err = c.discoverMediaWiki(cfg.BaseURL, pagePath, cfg.DiscoverFilter)
	case "github_wiki":
		urls, err = c.discoverGitHubWiki(cfg.BaseURL)
	case "html":
		urls, err = c.discoverHTML(cfg.BaseURL, cfg.PagePath, cfg.MaxDepth)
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

func (c *Crawler) discoverSitemap(sitemapURL string) ([]string, error) {
	log.Printf("Discovering URLs from sitemap: %s", sitemapURL)

	resp, err := c.client.Get(sitemapURL)
	if err != nil {
		return nil, fmt.Errorf("fetch sitemap: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read sitemap: %w", err)
	}

	var si SitemapIndex
	if err := xml.Unmarshal(body, &si); err == nil && len(si.Sitemaps) > 0 {
		var allURLs []string
		for _, s := range si.Sitemaps {
			urls, err := c.fetchSingleSitemap(s.Loc)
			if err != nil {
				log.Printf("Warning: sitemap %s: %v", s.Loc, err)
				continue
			}
			allURLs = append(allURLs, urls...)
		}
		return allURLs, nil
	}

	var us UrlSet
	if err := xml.Unmarshal(body, &us); err != nil {
		return nil, fmt.Errorf("parse sitemap: %w", err)
	}

	var urls []string
	for _, u := range us.URLs {
		if strings.TrimSpace(u.Loc) != "" {
			urls = append(urls, u.Loc)
		}
	}

	log.Printf("Found %d URLs from sitemap", len(urls))
	return urls, nil
}

func (c *Crawler) fetchSingleSitemap(sitemapURL string) ([]string, error) {
	resp, err := c.client.Get(sitemapURL)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", sitemapURL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", sitemapURL, err)
	}

	var us UrlSet
	if err := xml.Unmarshal(body, &us); err != nil {
		return nil, fmt.Errorf("parse %s: %w", sitemapURL, err)
	}

	var urls []string
	for _, u := range us.URLs {
		if strings.TrimSpace(u.Loc) != "" {
			urls = append(urls, u.Loc)
		}
	}

	return urls, nil
}

type mwQuery struct {
	BatchComplete string `json:"batchcomplete"`
	Continue      struct {
		ApContinue string `json:"apcontinue"`
		Continue   string `json:"continue"`
	} `json:"continue"`
	Query struct {
		AllPages []struct {
			PageID int    `json:"pageid"`
			Title  string `json:"title"`
		} `json:"allpages"`
	} `json:"query"`
}

func (c *Crawler) discoveryGet(apiURL string) ([]byte, error) {
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "NeowsPack-DocIndexer/2.0")
	req.Header.Set("Accept", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body[:min(len(body), 200)]))
	}
	return body, nil
}

func (c *Crawler) discoverMediaWiki(baseURL, pagePath, filter string) ([]string, error) {
	apiURL := strings.TrimRight(baseURL, "/") + "/api.php"
	log.Printf("Discovering URLs from MediaWiki API: %s (filter: %q, page_path: %s)", apiURL, filter, pagePath)

	var allTitles []string

	if filter != "" {
		if strings.HasPrefix(filter, "category:") {
			cat := strings.TrimPrefix(filter, "category:")
			cmContinue := ""
			for {
				u := fmt.Sprintf("%s?action=query&list=categorymembers&cmtitle=Category:%s&cmlimit=500&format=json",
					apiURL, url.QueryEscape(cat))
				if cmContinue != "" {
					u += "&cmcontinue=" + url.QueryEscape(cmContinue)
				}

				body, err := c.discoveryGet(u)
				if err != nil {
					return nil, fmt.Errorf("MW categorymembers request: %w", err)
				}

				var q struct {
					Continue *struct {
						CmContinue string `json:"cmcontinue"`
						Continue   string `json:"continue"`
					} `json:"continue"`
					Query struct {
						CategoryMembers []struct {
							Title string `json:"title"`
						} `json:"categorymembers"`
					} `json:"query"`
				}
				if err := json.Unmarshal(body, &q); err != nil {
					return nil, fmt.Errorf("parse MW categorymembers: %w", err)
				}
				for _, m := range q.Query.CategoryMembers {
					allTitles = append(allTitles, m.Title)
				}
				if q.Continue == nil || q.Continue.CmContinue == "" {
					break
				}
				cmContinue = q.Continue.CmContinue
			}
		} else {
			srContinue := ""
			for {
				u := fmt.Sprintf("%s?action=query&list=search&srsearch=%s&srlimit=500&format=json",
					apiURL, url.QueryEscape(filter))
				if srContinue != "" {
					u += "&sroffset=" + url.QueryEscape(srContinue)
				}

				body, err := c.discoveryGet(u)
				if err != nil {
					return nil, fmt.Errorf("MW search request: %w", err)
				}

				var q struct {
					Continue *struct {
						Sroffset int    `json:"sroffset"`
						Continue string `json:"continue"`
					} `json:"continue"`
					Query struct {
						Search []struct {
							Title string `json:"title"`
						} `json:"search"`
					} `json:"query"`
				}
				if err := json.Unmarshal(body, &q); err != nil {
					return nil, fmt.Errorf("parse MW search: %w", err)
				}
				for _, r := range q.Query.Search {
					allTitles = append(allTitles, r.Title)
				}
				if q.Continue == nil || q.Continue.Sroffset == 0 {
					break
				}
				srContinue = fmt.Sprint(q.Continue.Sroffset)
			}
		}
	} else {
		apContinue := ""
		for {
			u := fmt.Sprintf("%s?action=query&list=allpages&aplimit=500&format=json", apiURL)
			if apContinue != "" {
				u += "&apcontinue=" + url.QueryEscape(apContinue)
			}

			body, err := c.discoveryGet(u)
			if err != nil {
				return nil, fmt.Errorf("mediawiki API request: %w", err)
			}

			var q mwQuery
			if err := json.Unmarshal(body, &q); err != nil {
				return nil, fmt.Errorf("parse MW response: %w", err)
			}
			for _, p := range q.Query.AllPages {
				allTitles = append(allTitles, p.Title)
			}
			if q.Continue.ApContinue == "" {
				break
			}
			apContinue = q.Continue.ApContinue
		}
	}

	base := strings.TrimRight(baseURL, "/")
	pagePrefix := strings.TrimRight(pagePath, "/") + "/"
	var urls []string
	for _, title := range allTitles {
		urls = append(urls, base+pagePrefix+url.QueryEscape(strings.ReplaceAll(title, " ", "_")))
	}

	log.Printf("Found %d pages from MediaWiki API", len(urls))
	return urls, nil
}

func (c *Crawler) discoverGitHubWiki(baseURL string) ([]string, error) {
	repoPath := strings.TrimPrefix(baseURL, "https://github.com/")
	repoPath = strings.TrimPrefix(repoPath, "http://github.com/")
	repoPath = strings.TrimRight(repoPath, "/")

	wikiURL := fmt.Sprintf("https://github.com/%s/wiki", repoPath)
	log.Printf("Discovering URLs from GitHub Wiki: %s", wikiURL)

	code, html, err := c.FetchPage(wikiURL)
	if err != nil || code != 200 {
		return nil, fmt.Errorf("fetch wiki home (HTTP %d): %w", code, err)
	}

	var urls []string
	seen := make(map[string]bool)

	prefix := fmt.Sprintf("/%s/wiki/", repoPath)
	idx := 0
	for {
		pos := strings.Index(html[idx:], prefix)
		if pos < 0 {
			break
		}
		start := idx + pos
		end := strings.IndexAny(html[start:], "\"'#?")
		if end < 0 {
			break
		}
		link := html[start : start+end]
		link = strings.TrimRight(link, "/")
		if !seen[link] {
			seen[link] = true
			fullURL := "https://github.com" + link
			urls = append(urls, fullURL)
		}
		idx = start + 1
	}

	log.Printf("Found %d pages from GitHub Wiki", len(urls))
	return urls, nil
}

func (c *Crawler) discoverHTML(baseURL, pagePath string, maxDepth int) ([]string, error) {
	baseURL = strings.TrimRight(baseURL, "/")

	parsedBase, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base URL: %w", err)
	}
	baseHost := parsedBase.Host

	if parsedBase.Path != "" {
		baseURL += "/"
	}

	if maxDepth <= 0 {
		maxDepth = DefaultMaxDepth
	}
	maxPages := 500

	log.Printf("Discovering URLs from HTML crawling: %s (depth=%d, max=%d, path=%q)", baseURL, maxDepth, maxPages, pagePath)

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

			time.Sleep(time.Duration(c.delayMs) * time.Millisecond)

			code, html, err := c.FetchPage(pageURL)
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

	log.Printf("Found %d pages from HTML crawl of %s", len(allURLs), baseURL)
	return allURLs, nil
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

func (c *Crawler) currentUserAgent() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.userAgents[c.agentIndex]
}

func (c *Crawler) nextUserAgent() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	ua := c.userAgents[c.agentIndex]
	c.agentIndex = (c.agentIndex + 1) % len(c.userAgents)
	return ua
}

func (c *Crawler) doFetch(pageURL string) (int, string, error) {
	req, err := http.NewRequest("GET", pageURL, nil)
	if err != nil {
		return 0, "", fmt.Errorf("create request: %w", err)
	}

	ua := c.nextUserAgent()
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")

	resp, err := c.client.Do(req)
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

func (c *Crawler) FetchPage(pageURL string) (int, string, error) {
	parsed, err := url.Parse(pageURL)
	if err != nil {
		return 0, "", fmt.Errorf("parse URL: %w", err)
	}
	baseURL := fmt.Sprintf("%s://%s", parsed.Scheme, parsed.Host)

	// Robots.txt check — fetch once per site, cache in robotsCache
	c.mu.Lock()
	robots, ok := c.robotsCache[baseURL]
	if !ok {
		robots, err = FetchRobotsTxt(baseURL, c.client, c.currentUserAgent())
		if err != nil {
			log.Printf("Warning: robots.txt fetch failed for %s: %v", baseURL, err)
		}
		c.robotsCache[baseURL] = robots
	}
	c.mu.Unlock()

	if robots != nil && !robots.IsAllowed(pageURL) {
		return 0, "", fmt.Errorf("blocked by robots.txt")
	}

	// Rate limiter — one per site
	c.mu.Lock()
	limiter, ok := c.limiters[baseURL]
	if !ok {
		delay := time.Duration(c.delayMs) * time.Millisecond
		if robots != nil && robots.CrawlDelay() > 0 {
			delay = robots.CrawlDelay()
		}
		limiter = NewRateLimiter(delay)
		c.limiters[baseURL] = limiter
	}
	c.mu.Unlock()

	limiter.Wait()

	// Fetch with exponential backoff on transient errors
	b := NewBackoff()
	for attempt := 0; attempt < maxRetries; attempt++ {
		status, html, err := c.doFetch(pageURL)
		if err == nil {
			return status, html, nil
		}

		if status == http.StatusTooManyRequests || status == http.StatusServiceUnavailable || (status >= 500 && status < 600) {
			b.Increment()
			d := b.Duration()
			log.Printf("Retryable HTTP %d for %s, backing off %v (attempt %d/%d)", status, pageURL, d, attempt+1, maxRetries)
			time.Sleep(d)
			continue
		}

		return status, "", err
	}

	return 0, "", fmt.Errorf("max retries (%d) exceeded for %s", maxRetries, pageURL)
}

func (c *Crawler) emitEvent(typ EventType, siteID, siteName, url string, progress float64, pagesDone, pagesTotal, chunks int, errStr string) {
	if c.eventBus == nil {
		return
	}
	c.eventBus.Publish(CrawlEvent{
		Type:       typ,
		SiteID:     siteID,
		SiteName:   siteName,
		URL:        url,
		Progress:   progress,
		PagesDone:  pagesDone,
		PagesTotal: pagesTotal,
		Chunks:     chunks,
		Error:      errStr,
		Timestamp:  time.Now(),
	})
}
