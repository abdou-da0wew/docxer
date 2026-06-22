package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/rs/cors"

	"github.com/neowspack/docxer/core/config"
	"github.com/neowspack/docxer/core/graceful"
	mw "github.com/neowspack/docxer/core/middleware"
	"github.com/neowspack/docxer/core/types"
	"github.com/neowspack/docxer/flows"
	"github.com/neowspack/docxer/mergers"
	doccrawler "github.com/neowspack/docxer/scopes/doc.crawler"
	docstorage "github.com/neowspack/docxer/scopes/doc.storage"
	"github.com/neowspack/docxer/web"
)

var store *docstorage.Store
var cfg *config.Config
var startTime time.Time
var eventBus *doccrawler.EventBus

func main() {
	for _, arg := range os.Args[1:] {
		if arg == "--help" || arg == "-h" {
			fmt.Fprintf(os.Stderr, "Usage: serve [--config <path>]\n")
			os.Exit(0)
		}
	}

	configPath := flagDefault("--config", "config/config.json")
	if len(os.Args) > 1 && strings.HasPrefix(os.Args[1], "--config=") {
		configPath = strings.TrimPrefix(os.Args[1], "--config=")
	} else if len(os.Args) > 2 && os.Args[1] == "--config" {
		configPath = os.Args[2]
	}

	var err error
	cfg, err = config.Load(configPath)
	if err != nil {
		log.Fatalf("Load config: %v", err)
	}
	startTime = time.Now()

	logger := log.New(os.Stderr, "[serve] ", log.LstdFlags|log.Lshortfile)
	logger.Printf("Starting Dashboard server")
	logger.Printf("Data directory: %s", cfg.DataDir)

	store = docstorage.New(cfg.DataDir)
	if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
		logger.Fatalf("Create data dir: %v", err)
	}

	eventBus = doccrawler.NewEventBus()
	defer eventBus.Close()

	r := chi.NewRouter()
	r.Use(mw.Recovery(logger))
	r.Use(mw.RequestLogger(logger))
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.Timeout(60 * time.Second))

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})
	r.Use(c.Handler)

	r.Get("/healthz", handleHealthz)
	r.Get("/readyz", handleReadyz)

	r.Route("/api/v2", func(r chi.Router) {
		r.Get("/health", handleHealth)
		r.Get("/stats", handleStats)
		r.Get("/events", sseHandler(eventBus))
		r.Get("/sites", handleListSites)
		r.Post("/sites", handleAddSite)
		r.Get("/sites/{id}", handleGetSite)
		r.Delete("/sites/{id}", handleRemoveSite)
		r.Post("/sites/{id}/crawl", handleCrawlSite)
		r.Post("/sites/{id}/index", handleIndexSite)
		r.Post("/search", handleSearch)
	})

	dashFS, err := fs.Sub(web.DashboardHTML, ".")
	if err != nil {
		logger.Fatalf("Dashboard embed: %v", err)
	}
	r.Get("/dashboard/*", func(w http.ResponseWriter, r *http.Request) {
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/dashboard")
		if r.URL.Path == "" || r.URL.Path == "/" {
			r.URL.Path = "/dashboard.html"
		}
		http.FileServer(http.FS(dashFS)).ServeHTTP(w, r)
	})
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/dashboard/", http.StatusFound)
	})

	addr := fmt.Sprintf("%s:%d", cfg.Serve.Host, cfg.Serve.Port)
	logger.Printf("Dashboard: http://%s/", addr)
	logger.Printf("API:       http://%s/api/v2/", addr)
	logger.Printf("MCP:       run 'bin/mcp' for stdio MCP server")

	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadTimeout:       cfg.Serve.ReadTimeout,
		ReadHeaderTimeout: cfg.Serve.ReadHeaderTimeout,
		WriteTimeout:      cfg.Serve.WriteTimeout,
		IdleTimeout:       cfg.Serve.IdleTimeout,
		MaxHeaderBytes:    1 << 20,
	}

	ctx := graceful.WatchSignals(context.Background(), logger.Printf)

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Server: %v", err)
		}
	}()

	<-ctx.Done()
	logger.Printf("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Printf("Server shutdown error: %v", err)
	}
	logger.Printf("Server stopped")
}

func handleHealthz(w http.ResponseWriter, r *http.Request) {
	jsonResp(w, http.StatusOK, map[string]string{"status": "ok"})
}

func handleReadyz(w http.ResponseWriter, r *http.Request) {
	_, err := store.ListSites()
	if err != nil {
		jsonError(w, http.StatusServiceUnavailable, "NOT_READY", "Storage not accessible")
		return
	}
	jsonResp(w, http.StatusOK, map[string]string{"status": "ok"})
}

func sseHandler(bus *doccrawler.EventBus) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		id, ch := bus.Subscribe()
		defer bus.Unsubscribe(id)

		notify := r.Context().Done()

		for {
			select {
			case <-notify:
				return
			case event := <-ch:
				data, _ := json.Marshal(event)
				fmt.Fprintf(w, "data: %s\n\n", data)
				w.(http.Flusher).Flush()
			}
		}
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	jsonResp(w, http.StatusOK, map[string]interface{}{
		"status":  "ok",
		"version": "2.0.0",
		"uptime":  time.Since(startTime).Round(time.Second).String(),
	})
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	sites, err := store.ListSites()
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "STATS_FAILED", err.Error())
		return
	}

	totalPages := 0
	totalChunks := 0
	totalWords := 0

	for _, site := range sites {
		totalPages += site.PageCount
		totalChunks += site.ChunkCount
		idx, err := store.LoadIndex(site.ID)
		if err == nil && idx != nil {
			totalWords += idx.TotalWords
		}
	}

	jsonResp(w, http.StatusOK, types.Stats{
		Version:     "2.0.0",
		Uptime:      time.Since(startTime).Round(time.Second).String(),
		TotalSites:  len(sites),
		TotalPages:  totalPages,
		TotalChunks: totalChunks,
		TotalWords:  totalWords,
	})
}

func handleListSites(w http.ResponseWriter, r *http.Request) {
	sites, err := store.ListSites()
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "LIST_FAILED", err.Error())
		return
	}
	if sites == nil {
		sites = []*types.SiteConfig{}
	}
	jsonResp(w, http.StatusOK, map[string]interface{}{
		"sites": sites,
		"total": len(sites),
	})
}

func handleAddSite(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name           string `json:"name"`
		SitemapURL     string `json:"sitemap_url"`
		BaseURL        string `json:"base_url"`
		DiscoverMethod string `json:"discover_method"`
		DiscoverFilter string `json:"discover_filter"`
		PagePath       string `json:"page_path"`
		URLFilter      string `json:"url_filter"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}
	if req.Name == "" {
		jsonError(w, http.StatusBadRequest, "MISSING_FIELDS", "name is required")
		return
	}

	site, err := store.AddSite(req.Name, req.SitemapURL, req.BaseURL, req.DiscoverMethod, req.DiscoverFilter, req.PagePath, req.URLFilter)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "ADD_FAILED", err.Error())
		return
	}

	jsonResp(w, http.StatusCreated, site)
}

func handleGetSite(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	site, err := store.GetSite(id)
	if err != nil {
		jsonError(w, http.StatusNotFound, "NOT_FOUND", "Site not found")
		return
	}
	jsonResp(w, http.StatusOK, site)
}

func handleRemoveSite(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := store.RemoveSite(id); err != nil {
		jsonError(w, http.StatusInternalServerError, "REMOVE_FAILED", err.Error())
		return
	}
	jsonResp(w, http.StatusOK, map[string]string{"status": "removed", "id": id})
}

func handleCrawlSite(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_, err := store.GetSite(id)
	if err != nil {
		jsonError(w, http.StatusNotFound, "NOT_FOUND", "Site not found")
		return
	}

	go func() {
		if err := flows.CrawlSite(context.Background(), cfg, store, id, &flows.CrawlSiteOptions{EventBus: eventBus}); err != nil {
			log.Printf("Crawl failed for %s: %v", id, err)
		}
	}()

	jsonResp(w, http.StatusAccepted, map[string]interface{}{
		"status":  "crawl_started",
		"site_id": id,
		"message": "Crawling in background. Check site for updates.",
	})
}

func handleIndexSite(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_, err := store.GetSite(id)
	if err != nil {
		jsonError(w, http.StatusNotFound, "NOT_FOUND", "Site not found")
		return
	}

	go func() {
		if err := flows.ReindexSite(id, store, &flows.ReindexOptions{EventBus: eventBus}); err != nil {
			log.Printf("Index failed for %s: %v", id, err)
		}
	}()

	jsonResp(w, http.StatusAccepted, map[string]interface{}{
		"status":  "index_started",
		"site_id": id,
		"message": "Indexing in background. Check site for updates.",
	})
}

func handleSearch(w http.ResponseWriter, r *http.Request) {
	var query struct {
		Text     string `json:"text"`
		SiteID   string `json:"site_id,omitempty"`
		Category string `json:"category,omitempty"`
		Limit    int    `json:"limit,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&query); err != nil {
		jsonError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}
	if query.Text == "" {
		jsonError(w, http.StatusBadRequest, "MISSING_QUERY", "text field required")
		return
	}
	if query.Limit <= 0 || query.Limit > 50 {
		query.Limit = 10
	}

	start := time.Now()

	var err error
	var results []types.SearchResult
	if query.SiteID != "" {
		results, err = mergers.SearchSite(query.SiteID, query.Text, query.Limit, store)
	} else {
		results, err = mergers.SearchAll(query.Text, query.Limit, store)
	}
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "SEARCH_FAILED", err.Error())
		return
	}
	if results == nil {
		results = []types.SearchResult{}
	}

	tookMs := time.Since(start).Milliseconds()

	jsonResp(w, http.StatusOK, types.SearchResponse{
		Results:   results,
		TotalHits: len(results),
		TookMs:    tookMs,
		Query:     query.Text,
	})
}

func jsonResp(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, status int, code, message string) {
	jsonResp(w, status, map[string]interface{}{
		"error": map[string]string{"code": code, "message": message},
	})
}

func flagDefault(name, value string) string {
	for i, arg := range os.Args {
		if arg == name && i+1 < len(os.Args) {
			return os.Args[i+1]
		}
	}
	return value
}
