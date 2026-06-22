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
	siteID := flag.String("site", "", "index specific site ID only")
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
	var bar *cli.ProgressTracker

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for evt := range ch {
			switch evt.Type {
			case doccrawler.EventIndexStart:
				total := evt.Chunks
				if total <= 0 {
					total = evt.PagesTotal
				}
				if total > 0 {
					if bar != nil {
						bar.Finish()
					}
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

	opts := &flows.ReindexOptions{EventBus: bus}

	indexErr := error(nil)
	if *siteID != "" {
		fmt.Fprintf(os.Stderr, "Indexing site: %s\n", *siteID)
		indexErr = flows.ReindexSite(*siteID, store, opts)
	} else {
		fmt.Fprintln(os.Stderr, "Indexing all sites...")
		indexErr = flows.ReindexAll(store, opts)
	}

	bus.Unsubscribe(subID)
	wg.Wait()

	if indexErr != nil {
		if ctx.Err() != nil {
			fmt.Fprintf(os.Stderr, "\rInterrupted — shutting down...\n")
			os.Exit(130)
		}
		log.Fatalf("index failed: %v", indexErr)
	}

	fmt.Fprintf(os.Stderr, "\r✓ Index complete — %s\n", time.Since(startTime).Round(time.Second))
}
