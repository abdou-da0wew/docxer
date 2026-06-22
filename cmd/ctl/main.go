package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/neowspack/docxer/cli"
	"github.com/neowspack/docxer/core/config"
	"github.com/neowspack/docxer/core/graceful"
	"github.com/neowspack/docxer/core/types"
	"github.com/neowspack/docxer/mergers"
	"github.com/neowspack/docxer/pkg/ai"
	pkgtypes "github.com/neowspack/docxer/pkg/types"
	doccrawler "github.com/neowspack/docxer/scopes/doc.crawler"
	docstorage "github.com/neowspack/docxer/scopes/doc.storage"
)

func main() {
	for _, arg := range os.Args[1:] {
		if arg == "--help" || arg == "-h" {
			printUsage()
			os.Exit(0)
		}
	}

	configPath := findConfigPath()

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	store := docstorage.New(cfg.DataDir)

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	logger := log.New(os.Stderr, "", 0)
	ctx := graceful.WatchSignals(context.Background(), logger.Printf)

	command := os.Args[1]

	var exitCode int
	switch command {
	case "sites":
		handleSites(store, os.Args[2:])
	case "crawl":
		exitCode = handleCrawl(ctx, store, cfg, os.Args[2:])
	case "index":
		handleIndex(store, cfg, os.Args[2:])
	case "search":
		handleSearch(store, os.Args[2:])
	case "stats":
		handleStats(store)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}

	if exitCode != 0 {
		os.Exit(exitCode)
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `Usage: ctl <command> [args...]

Commands:
  sites list                   List all registered sites
  sites add <name> <url>       Add a new site (use discover_method html for static sites)
  sites remove <id>            Remove a site
  crawl <site_id>              Crawl a site's documentation pages
  index <site_id>              Build search index for a crawled site
  search <query>               Search across indexed sites
  stats                        Show global statistics

Global flags:
  --config <path>              Path to config file (default: config/config.json)

Run 'ctl <command> --help' for command-specific help.
`)
}

func findConfigPath() string {
	for i, arg := range os.Args {
		if arg == "--config" && i+1 < len(os.Args) {
			return os.Args[i+1]
		}
	}
	return "config/config.json"
}

// ---------------------------------------------------------------------------
// Command: sites
// ---------------------------------------------------------------------------

func handleSites(store *docstorage.Store, args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: ctl sites <list|add|remove> [args...]")
		os.Exit(1)
	}

	sub := args[0]
	switch sub {
	case "list":
		handleSitesList(store)
	case "add":
		handleSitesAdd(store, args[1:])
	case "remove":
		handleSitesRemove(store, args[1:])
	default:
		fmt.Fprintf(os.Stderr, "Unknown subcommand: %s\n", sub)
		fmt.Fprintln(os.Stderr, "Usage: ctl sites <list|add|remove> [args...]")
		os.Exit(1)
	}
}

func handleSitesList(store *docstorage.Store) {
	sites, err := store.ListSites()
	if err != nil {
		log.Fatalf("Failed to list sites: %v", err)
	}

	if len(sites) == 0 {
		fmt.Println("No sites registered.")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "ID\tName\tSource\tMethod\tPages\tChunks\tLast Crawled\tLast Indexed")
	fmt.Fprintln(w, "--\t----\t------\t------\t-----\t------\t------------\t------------")

	for _, s := range sites {
		source := s.SitemapURL
		if source == "" {
			source = s.BaseURL
		}
		method := s.DiscoverMethod
		if method == "" {
			method = "sitemap"
		}
		lastCrawled := s.LastCrawledAt
		if lastCrawled == "" {
			lastCrawled = "-"
		}
		lastIndexed := s.LastIndexedAt
		if lastIndexed == "" {
			lastIndexed = "-"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%d\t%d\t%s\t%s\n",
			s.ID, s.Name, source, method, s.PageCount, s.ChunkCount,
			lastCrawled, lastIndexed,
		)
	}
	w.Flush()
	fmt.Printf("\nTotal sites: %d\n", len(sites))
}

func handleSitesAdd(store *docstorage.Store, args []string) {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: ctl sites add <name> <sitemap_url|base_url> [discover_method] [discover_filter] [page_path] [url_filter]")
		fmt.Fprintln(os.Stderr, "  discover_method: sitemap (default), mediawiki, github_wiki, html")
		fmt.Fprintln(os.Stderr, "  discover_filter: category:Name (mediawiki), or search term (mediawiki)")
		fmt.Fprintln(os.Stderr, "  page_path: page URL prefix (default /w/ , use /wiki/ for some wikis)")
		fmt.Fprintln(os.Stderr, "  url_filter: regex to filter URLs (e.g. '^https?://docs\\\\.fabricmc\\\\.net/(?!\\\\w{2}_\\\\w{2}/)' )")
		os.Exit(1)
	}

	name := args[0]
	url := args[1]
	discoverMethod := ""
	discoverFilter := ""
	pagePath := ""
	urlFilter := ""
	if len(args) > 2 {
		discoverMethod = args[2]
	}
	if len(args) > 3 {
		discoverFilter = args[3]
	}
	if len(args) > 4 {
		pagePath = args[4]
	}
	if len(args) > 5 {
		urlFilter = args[5]
	}

	var sitemapURL, baseURL string
	switch discoverMethod {
	case "mediawiki", "github_wiki", "html":
		baseURL = url
	case "sitemap", "":
		sitemapURL = url
		discoverMethod = "sitemap"
	default:
		sitemapURL = url
	}

	site, err := store.AddSite(name, sitemapURL, baseURL, discoverMethod, discoverFilter, pagePath, urlFilter)
	if err != nil {
		log.Fatalf("Failed to add site: %v", err)
	}

	source := site.SitemapURL
	if source == "" {
		source = site.BaseURL
	}

	fmt.Printf("Site added successfully:\n")
	fmt.Printf("  ID:              %s\n", site.ID)
	fmt.Printf("  Name:            %s\n", site.Name)
	fmt.Printf("  Source:          %s\n", source)
	fmt.Printf("  Discover Method: %s\n", site.DiscoverMethod)
	if site.DiscoverFilter != "" {
		fmt.Printf("  Discover Filter: %s\n", site.DiscoverFilter)
	}
	if site.PagePath != "" && site.PagePath != "/w/" {
		fmt.Printf("  Page Path:       %s\n", site.PagePath)
	}
	fmt.Printf("\nNext steps:\n")
	fmt.Printf("  1. Run 'ctl crawl %s' to crawl pages\n", site.ID)
	fmt.Printf("  2. Run 'ctl index %s' to build the search index\n", site.ID)
}

func handleSitesRemove(store *docstorage.Store, args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: ctl sites remove <id>")
		os.Exit(1)
	}

	id := args[0]
	if err := store.RemoveSite(id); err != nil {
		log.Fatalf("Failed to remove site: %v", err)
	}

	fmt.Printf("Site '%s' removed successfully.\n", id)
}

// ---------------------------------------------------------------------------
// Command: crawl
// ---------------------------------------------------------------------------

func handleCrawl(ctx context.Context, store *docstorage.Store, cfg *config.Config, args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: ctl crawl <site_id>")
		return 1
	}

	siteID := args[0]

	site, err := store.GetSite(siteID)
	if err != nil {
		log.Fatalf("Site '%s' not found. Use 'ctl sites list' to see available sites.", siteID)
	}

	bus := doccrawler.NewEventBus()
	defer bus.Close()
	subID, ch := bus.Subscribe()
	defer bus.Unsubscribe(subID)

	startTime := time.Now()
	spinner := cli.NewSpinner(fmt.Sprintf("Discovering pages for %s...", site.Name))

	errCh := make(chan error, 1)
	go func() {
		_, err := mergers.CrawlDiscover(ctx, cfg, store, siteID, bus)
		errCh <- err
	}()

	var bar *cli.ProgressTracker
	for {
		select {
		case <-ctx.Done():
			if spinner != nil {
				spinner.Stop()
				spinner = nil
			}
			if bar != nil {
				bar.Finish()
			}
			fmt.Fprintf(os.Stderr, "\rInterrupted — shutting down...\n")
			return 130
		case evt := <-ch:
			switch evt.Type {
			case doccrawler.EventCrawlStart:
				if spinner != nil {
					spinner.Stop()
					spinner = nil
				}
				if evt.PagesTotal > 0 {
					bar = cli.NewProgressTracker(cli.ProgressOptions{
						Description: fmt.Sprintf("Crawling %s", site.Name),
						Total:       evt.PagesTotal,
					})
				}
			case doccrawler.EventCrawlProgress:
				if bar != nil {
					bar.Set(evt.PagesDone)
				}
			case doccrawler.EventCrawlComplete:
				if bar != nil {
					bar.Finish()
					bar = nil
				}
			case doccrawler.EventCrawlError:
				if spinner != nil {
					spinner.Stop()
					spinner = nil
				}
				if bar != nil {
					bar.Finish()
					bar = nil
				}
				log.Fatalf("Crawl failed: %s", evt.Error)
			}
		case err := <-errCh:
			if spinner != nil {
				spinner.Stop()
				spinner = nil
			}
			if bar != nil {
				bar.Finish()
				bar = nil
			}
			if err != nil {
				log.Fatalf("Crawl failed: %v", err)
			}
			fmt.Printf("\r✓ Crawl complete — %s\n", time.Since(startTime).Round(time.Second))
			fmt.Printf("  Site: %s (%s)\n", site.Name, site.ID)
			fmt.Printf("  Next: ctl index %s\n", siteID)
			return 0
		}
	}
}

// ---------------------------------------------------------------------------
// Command: index
// ---------------------------------------------------------------------------

func handleIndex(store *docstorage.Store, cfg *config.Config, args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: ctl index <site_id> [--skip-ai]")
		os.Exit(1)
	}

	siteID := args[0]

	skipAI := false
	for _, a := range args[1:] {
		if a == "--skip-ai" {
			skipAI = true
			break
		}
	}

	site, err := store.GetSite(siteID)
	if err != nil {
		log.Fatalf("Site '%s' not found. Use 'ctl sites list' to see available sites.", siteID)
	}

	spinner := cli.NewSpinner(fmt.Sprintf("Processing pages for %s...", site.Name))

	index, err := store.ProcessPages(siteID)
	if err != nil {
		log.Fatalf("Failed to process pages: %v", err)
	}

	spinner.Stop()

	if !skipAI {
		if cfg.AI.BaseURL != "" {
			aiClient := ai.New(pkgtypes.AIConfig{
				BaseURL:    cfg.AI.BaseURL,
				Model:      cfg.AI.Model,
				APIKey:     cfg.AI.APIKey,
				MaxRetries: cfg.AI.MaxRetries,
				BatchSize:  cfg.AI.BatchSize,
			})
			aiSpinner := cli.NewSpinner(fmt.Sprintf("AI enrichment (%s, batch: %d)...", cfg.AI.Model, cfg.AI.BatchSize))
			aiChunks := make([]pkgtypes.Chunk, len(index.Chunks))
			for i, c := range index.Chunks {
				aiChunks[i] = pkgtypes.Chunk{
					ID:       c.ID,
					SiteID:   c.SiteID,
					URL:      c.URL,
					Title:    c.Title,
					Heading:  c.Heading,
					Content:  c.Content,
					Summary:  c.Summary,
					Tokens:   c.Tokens,
					Category: c.Category,
				}
			}
			aiClient.BatchSummarize(aiChunks, cfg.AI.BatchSize)
			aiSpinner.Stop()
		} else {
			fmt.Fprintf(os.Stderr, "  AI base URL not configured, skipping AI enrichment.\n")
		}
	}

	bus := doccrawler.NewEventBus()
	defer bus.Close()
	subID, evtCh := bus.Subscribe()
	defer bus.Unsubscribe(subID)

	var indexBar *cli.ProgressTracker
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for evt := range evtCh {
			switch evt.Type {
			case doccrawler.EventIndexStart:
				total := evt.Chunks
				if total <= 0 {
					total = evt.PagesTotal
				}
				if total > 0 {
					indexBar = cli.NewProgressTracker(cli.ProgressOptions{
						Description: fmt.Sprintf("Indexing %s", site.Name),
						Total:       total,
					})
				}
			case doccrawler.EventIndexComplete:
				if indexBar != nil {
					indexBar.Finish()
				}
			case doccrawler.EventIndexError:
				if indexBar != nil {
					indexBar.Finish()
				}
			}
		}
	}()

	index, err = mergers.IndexSite(siteID, store, bus)

	bus.Unsubscribe(subID)
	wg.Wait()

	if err != nil {
		log.Fatalf("Failed to index site: %v", err)
	}

	fmt.Printf("\n=== Index Complete ===\n")
	fmt.Printf("Site:          %s (%s)\n", site.Name, site.ID)
	fmt.Printf("Pages indexed: %d\n", index.Pages)
	fmt.Printf("Total chunks:  %d\n", index.TotalChunks)
	fmt.Printf("Total words:   %d\n", index.TotalWords)
	fmt.Printf("Categories:    %v\n", index.Categories)
	fmt.Printf("Vocabulary:    %d terms\n", len(index.TFIDF.Vocabulary))
}

// ---------------------------------------------------------------------------
// Command: search
// ---------------------------------------------------------------------------

func handleSearch(store *docstorage.Store, args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: ctl search <query> [--site SITE_ID] [--limit N]")
		os.Exit(1)
	}

	siteID := ""
	limit := 10
	queryArgs := []string{}

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--site":
			if i+1 < len(args) {
				siteID = args[i+1]
				i++
			}
		case "--limit":
			if i+1 < len(args) {
				fmt.Sscanf(args[i+1], "%d", &limit)
				i++
			}
		default:
			queryArgs = append(queryArgs, args[i])
		}
	}

	if len(queryArgs) == 0 {
		fmt.Fprintln(os.Stderr, "Error: search query is required")
		fmt.Fprintln(os.Stderr, "Usage: ctl search <query> [--site SITE_ID] [--limit N]")
		os.Exit(1)
	}

	queryText := strings.Join(queryArgs, " ")

	if limit <= 0 || limit > 50 {
		limit = 10
	}

	log.Printf("Searching for: %q", queryText)
	if siteID != "" {
		log.Printf("Filtering by site: %s", siteID)
	}
	log.Printf("Limit: %d results", limit)

	start := time.Now()

	var results []types.SearchResult
	var srchErr error
	if siteID != "" {
		results, srchErr = mergers.SearchSite(siteID, queryText, limit, store)
	} else {
		results, srchErr = mergers.SearchAll(queryText, limit, store)
	}
	if srchErr != nil {
		log.Fatalf("Search failed: %v", srchErr)
	}

	tookMs := time.Since(start).Milliseconds()

	if len(results) == 0 {
		fmt.Println("\nNo results found.")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "Score\tSite\tTitle\tURL")
	fmt.Fprintln(w, "-----\t----\t-----\t---")

	for _, r := range results {
		title := r.Title
		if len(title) > 60 {
			title = title[:57] + "..."
		}
		fmt.Fprintf(w, "%.4f\t%s\t%s\t%s\n", r.Score, r.SiteID, title, r.URL)
	}
	w.Flush()

	fmt.Printf("\n%d result(s) in %d ms\n", len(results), tookMs)
}

// ---------------------------------------------------------------------------
// Command: stats
// ---------------------------------------------------------------------------

func handleStats(store *docstorage.Store) {
	sites, err := store.ListSites()
	if err != nil {
		log.Fatalf("Failed to list sites: %v", err)
	}

	totalPages := 0
	totalChunks := 0
	totalWords := 0

	for _, s := range sites {
		totalPages += s.PageCount
		totalChunks += s.ChunkCount
		idx, err := store.LoadIndex(s.ID)
		if err == nil && idx != nil {
			totalWords += idx.TotalWords
		}
	}

	fmt.Println("=== Global Statistics ===")
	fmt.Printf("Version:       2.0.0\n")
	fmt.Printf("Total sites:   %d\n", len(sites))
	fmt.Printf("Total pages:   %d\n", totalPages)
	fmt.Printf("Total chunks:  %d\n", totalChunks)
	fmt.Printf("Total words:   %d\n", totalWords)

	if len(sites) > 0 {
		fmt.Println("\n--- Sites Detail ---")
		sorted := make([]*types.SiteConfig, len(sites))
		copy(sorted, sites)
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].Name < sorted[j].Name
		})
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "ID\tName\tPages\tChunks\tLast Indexed")
		fmt.Fprintln(w, "--\t----\t-----\t------\t------------")
		for _, s := range sorted {
			lastIdx := s.LastIndexedAt
			if lastIdx == "" {
				lastIdx = "-"
			}
			fmt.Fprintf(w, "%s\t%s\t%d\t%d\t%s\n",
				s.ID, s.Name, s.PageCount, s.ChunkCount, lastIdx)
		}
		w.Flush()
	}
}
