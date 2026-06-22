package docstorage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/neowspack/docxer/core/types"
	"github.com/neowspack/docxer/pkg/extract"
)

type Store struct {
	dataDir string
	mu      sync.Mutex
}

func New(dataDir string) *Store {
	return &Store{dataDir: dataDir}
}

func (s *Store) SavePage(siteID string, page *types.Page) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	dir := s.pagesDir(siteID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create pages dir: %w", err)
	}

	fname := sanitize(page.URL) + ".json"
	fpath := filepath.Join(dir, fname)

	data, err := json.MarshalIndent(page, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	if err := os.WriteFile(fpath, data, 0644); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	return nil
}

func (s *Store) LoadPages(siteID string) ([]types.Page, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	dir := s.pagesDir(siteID)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read pages dir: %w", err)
	}

	pages := make([]types.Page, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		fpath := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(fpath)
		if err != nil {
			continue
		}

		var page types.Page
		if err := json.Unmarshal(data, &page); err != nil {
			continue
		}
		pages = append(pages, page)
	}

	return pages, nil
}

func (s *Store) ProcessPages(siteID string) (*types.SiteIndex, error) {
	pages, err := s.LoadPages(siteID)
	if err != nil {
		return nil, fmt.Errorf("load pages: %w", err)
	}
	if len(pages) == 0 {
		return nil, fmt.Errorf("no pages found for site %s", siteID)
	}

	var allChunks []types.Chunk
	for _, p := range pages {
		ep := extract.Page{
			Title:       p.Title,
			Description: p.Description,
			Content:     p.Content,
			Category:    p.Category,
			Subcategory: p.Subcategory,
		}
		for _, h := range p.Headings {
			ep.Headings = append(ep.Headings, extract.Heading{
				Level:   h.Level,
				Text:    h.Text,
				Content: h.Content,
			})
		}

		chunks := extract.ChunkByHeadings(ep, p.URL)
		for i := range chunks {
			allChunks = append(allChunks, types.Chunk{
				ID:       chunks[i].ID,
				SiteID:   siteID,
				URL:      chunks[i].URL,
				Title:    chunks[i].Title,
				Heading:  chunks[i].Heading,
				Content:  chunks[i].Content,
				Category: p.Category,
				Tokens:   len(strings.Fields(chunks[i].Content)),
			})
		}
	}

	categories := collectCategories(pages)

	pageMeta := make(map[string]types.PageMeta, len(pages))
	totalWords := 0
	for _, p := range pages {
		pageMeta[p.URL] = types.PageMeta{
			URL:         p.URL,
			Title:       p.Title,
			Category:    p.Category,
			Subcategory: p.Subcategory,
			WordCount:   p.WordCount,
		}
		totalWords += p.WordCount
	}

	index := &types.SiteIndex{
		Version:      "2.0.0",
		SiteID:       siteID,
		CrawledAt:    time.Now().UTC(),
		Pages:        len(pages),
		TotalChunks:  len(allChunks),
		TotalWords:   totalWords,
		Categories:   categories,
		Chunks:       allChunks,
		PageMetadata: pageMeta,
	}

	return index, nil
}

func (s *Store) ClearPages(siteID string) error {
	dir := s.pagesDir(siteID)
	return os.RemoveAll(dir)
}

func (s *Store) GetSite(id string) (*types.SiteConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	path := filepath.Join(s.dataDir, "sites.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("site not found: %s", id)
		}
		return nil, fmt.Errorf("read sites: %w", err)
	}

	var scf types.SiteConfigFile
	if err := json.Unmarshal(data, &scf); err != nil {
		return nil, fmt.Errorf("parse sites: %w", err)
	}

	for _, s := range scf.Sites {
		if s.ID == id {
			return &s, nil
		}
	}
	return nil, fmt.Errorf("site not found: %s", id)
}

func (s *Store) ListSites() ([]*types.SiteConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	path := filepath.Join(s.dataDir, "sites.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read sites: %w", err)
	}

	var scf types.SiteConfigFile
	if err := json.Unmarshal(data, &scf); err != nil {
		return nil, fmt.Errorf("parse sites: %w", err)
	}

	var result []*types.SiteConfig
	for i := range scf.Sites {
		result = append(result, &scf.Sites[i])
	}
	return result, nil
}

func (s *Store) SaveIndex(siteID string, index *types.SiteIndex) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	dir := filepath.Join(s.dataDir, siteID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create index dir: %w", err)
	}

	data, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal index: %w", err)
	}

	path := filepath.Join(dir, "index.json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write index: %w", err)
	}
	return nil
}

func (s *Store) LoadIndex(siteID string) (*types.SiteIndex, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	path := filepath.Join(s.dataDir, siteID, "index.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read index: %w", err)
	}

	var index types.SiteIndex
	if err := json.Unmarshal(data, &index); err != nil {
		return nil, fmt.Errorf("parse index: %w", err)
	}
	return &index, nil
}

// ---------------------------------------------------------------------------
// Site CRUD
// ---------------------------------------------------------------------------

func (s *Store) AddSite(name, sitemapURL, baseURL, discoverMethod, discoverFilter, pagePath, urlFilter string) (*types.SiteConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := slugify(name)

	sites, err := s.readSites()
	if err != nil {
		return nil, err
	}

	for _, site := range sites {
		if site.ID == id {
			id = id + "_" + fmt.Sprint(time.Now().Unix())
			break
		}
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

	sites = append(sites, site)
	if err := s.writeSites(sites); err != nil {
		return nil, fmt.Errorf("save sites: %w", err)
	}

	return &site, nil
}

func (s *Store) RemoveSite(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sites, err := s.readSites()
	if err != nil {
		return fmt.Errorf("load sites: %w", err)
	}

	found := false
	var updated []types.SiteConfig
	for _, site := range sites {
		if site.ID == id {
			found = true
		} else {
			updated = append(updated, site)
		}
	}

	if !found {
		return fmt.Errorf("site '%s' not found", id)
	}

	os.RemoveAll(filepath.Join(s.dataDir, id))

	if err := s.writeSites(updated); err != nil {
		return fmt.Errorf("save sites: %w", err)
	}

	return nil
}

// readSites reads the sites.json file. Caller must hold s.mu.
func (s *Store) readSites() ([]types.SiteConfig, error) {
	path := filepath.Join(s.dataDir, "sites.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read sites: %w", err)
	}

	var scf types.SiteConfigFile
	if err := json.Unmarshal(data, &scf); err != nil {
		return nil, fmt.Errorf("parse sites: %w", err)
	}
	return scf.Sites, nil
}

// writeSites writes the sites.json file. Caller must hold s.mu.
func (s *Store) writeSites(sites []types.SiteConfig) error {
	sort.Slice(sites, func(i, j int) bool {
		return sites[i].Name < sites[j].Name
	})

	scf := types.SiteConfigFile{Sites: sites}
	data, err := json.MarshalIndent(scf, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal sites: %w", err)
	}

	path := filepath.Join(s.dataDir, "sites.json")
	if err := os.MkdirAll(s.dataDir, 0755); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}
	return os.WriteFile(path, data, 0644)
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

func (s *Store) pagesDir(siteID string) string {
	return filepath.Join(s.dataDir, siteID, "pages")
}

func collectCategories(pages []types.Page) []string {
	seen := make(map[string]bool)
	var cats []string
	for _, p := range pages {
		if p.Category != "" && !seen[p.Category] {
			seen[p.Category] = true
			cats = append(cats, p.Category)
		}
	}
	return cats
}

func sanitize(name string) string {
	name = strings.ReplaceAll(name, "https://", "")
	name = strings.ReplaceAll(name, "http://", "")
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, "?", "_")
	name = strings.ReplaceAll(name, "&", "_")
	name = strings.ReplaceAll(name, "=", "_")
	name = strings.ReplaceAll(name, "#", "_")
	name = strings.ReplaceAll(name, "%", "_")
	return name
}
