package registry

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/neowspack/docxer/core/types"
	"github.com/neowspack/docxer/scopes/doc.indexer"
	"github.com/neowspack/docxer/scopes/doc.searcher"
)

type Registry struct {
	mu       sync.RWMutex
	sites    map[string]*SiteEntry
	dataDirs []string
	cacheMax int
}

type SiteEntry struct {
	Config  types.SiteConfig
	Index   *types.SiteIndex
	loaded  bool
	loadErr error
}

func New(cfg types.Config, extraDataDirs ...string) *Registry {
	primaryDir := cfg.DataDir
	if primaryDir == "" {
		primaryDir = "./data"
	}
	dataDirs := []string{primaryDir}
	dataDirs = append(dataDirs, extraDataDirs...)

	cacheMax := cfg.CacheSize
	if cacheMax <= 0 {
		cacheMax = 10
	}
	return &Registry{
		sites:    make(map[string]*SiteEntry),
		dataDirs: dataDirs,
		cacheMax: cacheMax,
	}
}

func (r *Registry) Init() error {
	for _, dir := range r.dataDirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("create data dir %s: %w", dir, err)
		}
	}

	loadedIDs := make(map[string]bool)
	for i := len(r.dataDirs) - 1; i >= 0; i-- {
		dir := r.dataDirs[i]
		configPath := filepath.Join(dir, "sites.json")
		data, err := os.ReadFile(configPath)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return fmt.Errorf("read sites config from %s: %w", dir, err)
		}

		var scf types.SiteConfigFile
		if err := json.Unmarshal(data, &scf); err != nil {
			return fmt.Errorf("parse sites config from %s: %w", dir, err)
		}

		for j := range scf.Sites {
			s := &scf.Sites[j]
			if s.ID == "" {
				s.ID = slugify(s.Name)
			}
			if !loadedIDs[s.ID] {
				r.sites[s.ID] = &SiteEntry{Config: *s}
				loadedIDs[s.ID] = true
			}
		}
	}

	log.Printf("Registry initialized: %d sites across %d data dirs", len(r.sites), len(r.dataDirs))
	return nil
}

func (r *Registry) primaryDataDir() string {
	return r.dataDirs[0]
}

func (r *Registry) siteDataDir(id string) string {
	for _, dir := range r.dataDirs {
		indexPath := filepath.Join(dir, id, "index.json")
		if _, err := os.Stat(indexPath); err == nil {
			return dir
		}
	}
	return r.dataDirs[0]
}

func (r *Registry) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, entry := range r.sites {
		entry.Index = nil
	}

	return r.saveSites()
}

func (r *Registry) ListSites() []types.SiteConfig {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []types.SiteConfig
	for _, entry := range r.sites {
		result = append(result, entry.Config)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})

	return result
}

func (r *Registry) GetSite(id string) (*types.SiteConfig, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entry, ok := r.sites[id]
	if !ok {
		return nil, false
	}
	cfg := entry.Config
	return &cfg, true
}

func (r *Registry) AddSite(name, sitemapURL, baseURL, discoverMethod, discoverFilter, pagePath, urlFilter string) (*types.SiteConfig, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	id := slugify(name)
	if _, exists := r.sites[id]; exists {
		id = id + "_" + fmt.Sprint(time.Now().Unix())
	}

	site := types.SiteConfig{
		ID:             id,
		Name:           name,
		SitemapURL:     sitemapURL,
		BaseURL:        baseURL,
		DiscoverMethod: discoverMethod,
		DiscoverFilter: discoverFilter,
		PagePath:       pagePath,
		URLFilter:      urlFilter,
		Concurrency:    4,
		RequestDelayMs: 200,
		CreatedAt:      time.Now().UTC().Format(time.RFC3339),
	}

	r.sites[id] = &SiteEntry{Config: site}

	if err := r.saveSites(); err != nil {
		return nil, fmt.Errorf("save sites config: %w", err)
	}

	return &site, nil
}

func (r *Registry) RemoveSite(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.sites[id]; !ok {
		return fmt.Errorf("site '%s' not found", id)
	}

	delete(r.sites, id)

	r.clearSiteCache(id)

	for _, dir := range r.dataDirs {
		indexDir := filepath.Join(dir, id)
		os.RemoveAll(indexDir)
	}

	return r.saveSites()
}

func (r *Registry) clearSiteCache(id string) {
	entry, ok := r.sites[id]
	if ok {
		entry.Index = nil
		entry.loaded = false
	}
}

func (r *Registry) LoadIndex(id string) (*types.SiteIndex, error) {
	r.mu.Lock()
	entry, ok := r.sites[id]
	if !ok {
		r.mu.Unlock()
		return nil, fmt.Errorf("site '%s' not found", id)
	}

	if entry.loaded && entry.Index != nil {
		idx := entry.Index
		r.mu.Unlock()
		return idx, nil
	}
	r.mu.Unlock()

	return r.loadIndexFromDisk(id)
}

func (r *Registry) loadIndexFromDisk(id string) (*types.SiteIndex, error) {
	for _, dir := range r.dataDirs {
		indexPath := filepath.Join(dir, id, "index.json")

		data, err := os.ReadFile(indexPath)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("read index for '%s': %w", id, err)
		}

		var idx types.SiteIndex
		if err := json.Unmarshal(data, &idx); err != nil {
			return nil, fmt.Errorf("parse index for '%s': %w", id, err)
		}

		r.mu.Lock()
		if entry, ok := r.sites[id]; ok {
			cachedCount := 0
			for _, e := range r.sites {
				if e.loaded && e.Index != nil {
					cachedCount++
				}
			}

			if cachedCount >= r.cacheMax {
				r.evictLRU()
			}

			entry.Index = &idx
			entry.loaded = true
			entry.loadErr = nil
		}
		r.mu.Unlock()

		return &idx, nil
	}

	return nil, fmt.Errorf("index not found for site '%s'. Run crawl+index first", id)
}

func (r *Registry) evictLRU() {
	for _, entry := range r.sites {
		if entry.loaded {
			entry.Index = nil
			entry.loaded = false
			return
		}
	}
}

func (r *Registry) SaveIndex(id string, idx *types.SiteIndex) error {
	idx.SiteID = id

	saveDir := r.dataDirs[0]
	indexDir := filepath.Join(saveDir, id)
	if err := os.MkdirAll(indexDir, 0755); err != nil {
		return fmt.Errorf("create index dir: %w", err)
	}

	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal index: %w", err)
	}

	indexPath := filepath.Join(indexDir, "index.json")
	if err := os.WriteFile(indexPath, data, 0644); err != nil {
		return fmt.Errorf("write index: %w", err)
	}

	r.mu.Lock()
	if entry, ok := r.sites[id]; ok {
		entry.Index = idx
		entry.loaded = true
		entry.loadErr = nil
		entry.Config.PageCount = idx.Pages
		entry.Config.ChunkCount = idx.TotalChunks
		entry.Config.LastIndexedAt = time.Now().UTC().Format(time.RFC3339)
	}
	r.mu.Unlock()

	r.saveSites()

	return nil
}

func (r *Registry) GetStats() *types.Stats {
	r.mu.RLock()
	defer r.mu.RUnlock()

	totalPages := 0
	totalChunks := 0
	totalWords := 0
	loadedCount := 0

	for _, entry := range r.sites {
		totalPages += entry.Config.PageCount
		totalChunks += entry.Config.ChunkCount
		if entry.loaded {
			loadedCount++
		}
		if entry.Index != nil {
			totalWords += entry.Index.TotalWords
		}
	}

	return &types.Stats{
		Version:       "2.0.0",
		Uptime:        "0s",
		TotalSites:    len(r.sites),
		TotalPages:    totalPages,
		TotalChunks:   totalChunks,
		TotalWords:    totalWords,
		LoadedSites:   loadedCount,
		MemoryUsageMB: 0,
		Goroutines:    0,
	}
}

func (r *Registry) saveSites() error {
	var scf types.SiteConfigFile
	for _, entry := range r.sites {
		scf.Sites = append(scf.Sites, entry.Config)
	}

	sort.Slice(scf.Sites, func(i, j int) bool {
		return scf.Sites[i].Name < scf.Sites[j].Name
	})

	data, err := json.MarshalIndent(scf, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal sites: %w", err)
	}

	configPath := filepath.Join(r.dataDirs[0], "sites.json")
	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("write sites config: %w", err)
	}

	return nil
}

func (r *Registry) SearchAll(sites []string, query types.SearchQuery) ([]types.SearchResult, int64) {
	start := time.Now()
	var allResults []types.SearchResult

	siteList := sites
	if len(siteList) == 0 {
		r.mu.RLock()
		for id := range r.sites {
			siteList = append(siteList, id)
		}
		r.mu.RUnlock()
	}

	limit := query.Limit
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	resultChan := make(chan []types.SearchResult, len(siteList))
	var wg sync.WaitGroup

	for _, sid := range siteList {
		wg.Add(1)
		go func(siteID string) {
			defer wg.Done()
			idx, err := r.LoadIndex(siteID)
			if err != nil || idx == nil {
				return
			}

			results := docsearcher.Search(idx, query.Text, limit)
			if query.Category != "" {
				filtered := results[:0]
				for _, res := range results {
					if res.SiteID == "" {
						res.SiteID = siteID
					}
					chunk := lookupChunk(idx, res.ChunkID)
					if chunk != nil && chunk.Category == query.Category {
						filtered = append(filtered, res)
					}
				}
				results = filtered
			} else {
				for i := range results {
					results[i].SiteID = siteID
				}
			}

			resultChan <- results
		}(sid)
	}

	wg.Wait()
	close(resultChan)

	for results := range resultChan {
		allResults = append(allResults, results...)
	}

	sort.Slice(allResults, func(i, j int) bool {
		return allResults[i].Score > allResults[j].Score
	})

	if len(allResults) > limit {
		allResults = allResults[:limit]
	}

	elapsed := time.Since(start).Milliseconds()
	return allResults, elapsed
}

func lookupChunk(idx *types.SiteIndex, chunkID string) *types.Chunk {
	for i := range idx.Chunks {
		if idx.Chunks[i].ID == chunkID {
			return &idx.Chunks[i]
		}
	}
	return nil
}

func slugify(name string) string {
	name = strings.ToLower(name)
	name = strings.TrimSpace(name)
	var result strings.Builder
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
			result.WriteRune(r)
		} else if r == ' ' || r == '.' {
			result.WriteRune('-')
		}
	}
	return strings.Trim(result.String(), "-")
}

func BuildTFIDF(chunks []types.Chunk) *types.TFIDFIndex {
	return docindexer.BuildTFIDF(chunks)
}

func PrecomputeNorms(tfidf *types.TFIDFIndex) map[string]float64 {
	return docindexer.PrecomputeNorms(tfidf)
}

func PrecomputeIDFCache(tfidf *types.TFIDFIndex) map[string]float64 {
	return docindexer.PrecomputeIDFCache(tfidf)
}

func Tokenize(text string) []string {
	return docsearcher.Tokenize(text)
}

func TruncateSummary(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
