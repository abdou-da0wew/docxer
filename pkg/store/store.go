package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/neowspack/docxer/pkg/extract"
	"github.com/neowspack/docxer/pkg/types"
)

type Store struct {
	dataDir string
	mu      sync.Mutex
}

func New(dataDir string) *Store {
	return &Store{dataDir: dataDir}
}

func (s *Store) SavePage(siteID string, page types.Page) error {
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
