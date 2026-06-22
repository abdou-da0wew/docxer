package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/neowspack/docxer/cli"
	"github.com/neowspack/docxer/core/config"
	"github.com/neowspack/docxer/core/graceful"
	"github.com/neowspack/docxer/flows"
	doccrawler "github.com/neowspack/docxer/scopes/doc.crawler"
	docstorage "github.com/neowspack/docxer/scopes/doc.storage"
)

func main() {
	cfgPath := flag.String("config", "config/config.json", "config file path")
	siteID := flag.String("site", "", "crawl specific site ID only")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	logger := log.New(os.Stderr, "", 0)
	ctx := graceful.WatchSignals(context.Background(), logger.Printf)

	store := docstorage.New(cfg.DataDir)

	bus := doccrawler.NewEventBus()
	defer bus.Close()
	subID, ch := bus.Subscribe()
	defer bus.Unsubscribe(subID)

	startTime := time.Now()
	spinner := cli.NewSpinner("Discovering pages...")

	var bar *cli.ProgressTracker
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for evt := range ch {
			switch evt.Type {
			case doccrawler.EventCrawlStart:
				if spinner != nil {
					spinner.Stop()
					spinner = nil
				}
				if evt.PagesTotal > 0 {
					bar = cli.NewProgressTracker(cli.ProgressOptions{
						Description: fmt.Sprintf("Crawling %s", evt.SiteName),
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
			case doccrawler.EventIndexStart:
				total := evt.Chunks
				if total <= 0 {
					total = evt.PagesTotal
				}
				if total > 0 {
					bar = cli.NewProgressTracker(cli.ProgressOptions{
						Description: fmt.Sprintf("Indexing %s", evt.SiteName),
						Total:       total,
					})
				}
			case doccrawler.EventIndexComplete:
				if bar != nil {
					bar.Finish()
					bar = nil
				}
			case doccrawler.EventIndexError:
				if bar != nil {
					bar.Finish()
					bar = nil
				}
			}
		}
	}()

	opts := &flows.CrawlSiteOptions{EventBus: bus}

	crawlErr := error(nil)
	if *siteID != "" {
		fmt.Fprintf(os.Stderr, "Crawling site: %s\n", *siteID)
		crawlErr = flows.CrawlSite(ctx, cfg, store, *siteID, opts)
	} else {
		fmt.Fprintln(os.Stderr, "Crawling all sites...")
		crawlErr = flows.CrawlAll(ctx, cfg, store, opts)
	}

	bus.Unsubscribe(subID)
	wg.Wait()

	if crawlErr != nil {
		if ctx.Err() != nil {
			fmt.Fprintf(os.Stderr, "\rInterrupted — shutting down...\n")
			os.Exit(130)
		}
		log.Fatalf("crawl failed: %v", crawlErr)
	}

	fmt.Fprintf(os.Stderr, "\r✓ Crawl complete — %s\n", time.Since(startTime).Round(time.Second))
}
