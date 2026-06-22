package docstorage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/neowspack/docxer/core/types"
	"github.com/neowspack/docxer/pkg/extract"
	_ "modernc.org/sqlite"
)

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	pragmas := []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA foreign_keys=ON",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			db.Close()
			return nil, fmt.Errorf("pragma %s: %w", p, err)
		}
	}

	s := &SQLiteStore{db: db}
	if err := s.createTables(); err != nil {
		db.Close()
		return nil, fmt.Errorf("create tables: %w", err)
	}

	return s, nil
}

func (s *SQLiteStore) createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS sites (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		sitemap_url TEXT,
		base_url TEXT,
		discover_method TEXT,
		discover_filter TEXT,
		page_path TEXT,
		url_filter TEXT,
		concurrency INTEGER DEFAULT 4,
		request_delay_ms INTEGER DEFAULT 100,
		max_depth INTEGER DEFAULT 3,
		created_at TEXT,
		last_crawled_at TEXT,
		last_indexed_at TEXT,
		page_count INTEGER DEFAULT 0,
		chunk_count INTEGER DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS pages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		site_id TEXT NOT NULL,
		url TEXT NOT NULL,
		title TEXT,
		description TEXT,
		content TEXT,
		headings TEXT,
		category TEXT,
		subcategory TEXT,
		crawled_at TEXT,
		word_count INTEGER DEFAULT 0,
		UNIQUE(site_id, url)
	);

	CREATE VIRTUAL TABLE IF NOT EXISTS pages_fts USING fts5(
		title, description, content, category, subcategory,
		content='pages', content_rowid='id'
	);

	CREATE TABLE IF NOT EXISTS chunks (
		id TEXT PRIMARY KEY,
		site_id TEXT NOT NULL,
		url TEXT NOT NULL,
		title TEXT,
		heading TEXT,
		content TEXT,
		summary TEXT,
		tokens INTEGER DEFAULT 0,
		category TEXT
	);

	CREATE INDEX IF NOT EXISTS idx_chunks_site ON chunks(site_id);
	CREATE INDEX IF NOT EXISTS idx_pages_site ON pages(site_id);

	CREATE TABLE IF NOT EXISTS indexes (
		site_id TEXT PRIMARY KEY,
		version TEXT,
		crawled_at TEXT,
		pages INTEGER,
		total_chunks INTEGER,
		total_words INTEGER,
		categories TEXT,
		data BLOB
	);`

	_, err := s.db.Exec(schema)
	return err
}

func (s *SQLiteStore) SavePage(siteID string, page types.Page) error {
	headingsJSON, err := json.Marshal(page.Headings)
	if err != nil {
		return fmt.Errorf("marshal headings: %w", err)
	}

	crawledAtStr := ""
	if !page.CrawledAt.IsZero() {
		crawledAtStr = page.CrawledAt.Format(time.RFC3339)
	}

	result, err := s.db.Exec(`
		INSERT INTO pages(site_id, url, title, description, content, headings, category, subcategory, crawled_at, word_count)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(site_id, url) DO UPDATE SET
			title=excluded.title,
			description=excluded.description,
			content=excluded.content,
			headings=excluded.headings,
			category=excluded.category,
			subcategory=excluded.subcategory,
			crawled_at=excluded.crawled_at,
			word_count=excluded.word_count
	`, siteID, page.URL, page.Title, page.Description, page.Content, string(headingsJSON), page.Category, page.Subcategory, crawledAtStr, page.WordCount)
	if err != nil {
		return fmt.Errorf("insert page: %w", err)
	}

	rowID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("last insert id: %w", err)
	}

	_, err = s.db.Exec(`
		INSERT INTO pages_fts(rowid, title, description, content, category, subcategory)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(rowid) DO UPDATE SET
			title=excluded.title,
			description=excluded.description,
			content=excluded.content,
			category=excluded.category,
			subcategory=excluded.subcategory
	`, rowID, page.Title, page.Description, page.Content, page.Category, page.Subcategory)
	if err != nil {
		return fmt.Errorf("update fts: %w", err)
	}

	return nil
}

func (s *SQLiteStore) LoadPages(siteID string) ([]types.Page, error) {
	rows, err := s.db.Query(`
		SELECT url, title, description, content, headings, category, subcategory, crawled_at, word_count
		FROM pages WHERE site_id = ?
	`, siteID)
	if err != nil {
		return nil, fmt.Errorf("query pages: %w", err)
	}
	defer rows.Close()

	var pages []types.Page
	for rows.Next() {
		var (
			p          types.Page
			headingsStr string
			crawledAt  string
		)
		if err := rows.Scan(&p.URL, &p.Title, &p.Description, &p.Content, &headingsStr, &p.Category, &p.Subcategory, &crawledAt, &p.WordCount); err != nil {
			return nil, fmt.Errorf("scan page: %w", err)
		}
		if headingsStr != "" {
			if err := json.Unmarshal([]byte(headingsStr), &p.Headings); err != nil {
				return nil, fmt.Errorf("unmarshal headings: %w", err)
			}
		}
		if crawledAt != "" {
			t, err := time.Parse(time.RFC3339, crawledAt)
			if err == nil {
				p.CrawledAt = t
			}
		}
		pages = append(pages, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	if pages == nil {
		pages = []types.Page{}
	}
	return pages, nil
}

func (s *SQLiteStore) ProcessPages(siteID string) (*types.SiteIndex, error) {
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

func (s *SQLiteStore) GetSite(id string) (*types.SiteConfig, error) {
	var sc types.SiteConfig
	err := s.db.QueryRow(`
		SELECT id, name, sitemap_url, base_url, discover_method, discover_filter,
		       page_path, url_filter, concurrency, request_delay_ms, max_depth,
		       created_at, last_crawled_at, last_indexed_at, page_count, chunk_count
		FROM sites WHERE id = ?
	`, id).Scan(
		&sc.ID, &sc.Name, &sc.SitemapURL, &sc.BaseURL,
		&sc.DiscoverMethod, &sc.DiscoverFilter, &sc.PagePath, &sc.URLFilter,
		&sc.Concurrency, &sc.RequestDelayMs, &sc.MaxDepth,
		&sc.CreatedAt, &sc.LastCrawledAt, &sc.LastIndexedAt,
		&sc.PageCount, &sc.ChunkCount,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("site not found: %s", id)
		}
		return nil, fmt.Errorf("query site: %w", err)
	}
	return &sc, nil
}

func (s *SQLiteStore) ListSites() ([]types.SiteConfig, error) {
	rows, err := s.db.Query(`
		SELECT id, name, sitemap_url, base_url, discover_method, discover_filter,
		       page_path, url_filter, concurrency, request_delay_ms, max_depth,
		       created_at, last_crawled_at, last_indexed_at, page_count, chunk_count
		FROM sites ORDER BY name
	`)
	if err != nil {
		return nil, fmt.Errorf("query sites: %w", err)
	}
	defer rows.Close()

	var sites []types.SiteConfig
	for rows.Next() {
		var sc types.SiteConfig
		if err := rows.Scan(
			&sc.ID, &sc.Name, &sc.SitemapURL, &sc.BaseURL,
			&sc.DiscoverMethod, &sc.DiscoverFilter, &sc.PagePath, &sc.URLFilter,
			&sc.Concurrency, &sc.RequestDelayMs, &sc.MaxDepth,
			&sc.CreatedAt, &sc.LastCrawledAt, &sc.LastIndexedAt,
			&sc.PageCount, &sc.ChunkCount,
		); err != nil {
			return nil, fmt.Errorf("scan site: %w", err)
		}
		sites = append(sites, sc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	if sites == nil {
		sites = []types.SiteConfig{}
	}
	return sites, nil
}

func (s *SQLiteStore) AddSite(cfg types.SiteConfig) error {
	_, err := s.db.Exec(`
		INSERT INTO sites(id, name, sitemap_url, base_url, discover_method, discover_filter,
		                  page_path, url_filter, concurrency, request_delay_ms, max_depth,
		                  created_at, last_crawled_at, last_indexed_at, page_count, chunk_count)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, cfg.ID, cfg.Name, cfg.SitemapURL, cfg.BaseURL,
		cfg.DiscoverMethod, cfg.DiscoverFilter, cfg.PagePath, cfg.URLFilter,
		cfg.Concurrency, cfg.RequestDelayMs, cfg.MaxDepth,
		cfg.CreatedAt, cfg.LastCrawledAt, cfg.LastIndexedAt,
		cfg.PageCount, cfg.ChunkCount)
	if err != nil {
		return fmt.Errorf("insert site: %w", err)
	}
	return nil
}

func (s *SQLiteStore) RemoveSite(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM pages_fts WHERE rowid IN (SELECT id FROM pages WHERE site_id = ?)", id); err != nil {
		return fmt.Errorf("delete fts: %w", err)
	}
	if _, err := tx.Exec("DELETE FROM pages WHERE site_id = ?", id); err != nil {
		return fmt.Errorf("delete pages: %w", err)
	}
	if _, err := tx.Exec("DELETE FROM chunks WHERE site_id = ?", id); err != nil {
		return fmt.Errorf("delete chunks: %w", err)
	}
	if _, err := tx.Exec("DELETE FROM indexes WHERE site_id = ?", id); err != nil {
		return fmt.Errorf("delete indexes: %w", err)
	}

	result, err := tx.Exec("DELETE FROM sites WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete site: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return fmt.Errorf("site not found: %s", id)
	}

	return tx.Commit()
}

func (s *SQLiteStore) SaveIndex(siteID string, idx *types.SiteIndex) error {
	data, err := json.Marshal(idx)
	if err != nil {
		return fmt.Errorf("marshal index: %w", err)
	}

	categoriesJSON, err := json.Marshal(idx.Categories)
	if err != nil {
		return fmt.Errorf("marshal categories: %w", err)
	}

	_, err = s.db.Exec(`
		INSERT INTO indexes(site_id, version, crawled_at, pages, total_chunks, total_words, categories, data)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(site_id) DO UPDATE SET
			version=excluded.version,
			crawled_at=excluded.crawled_at,
			pages=excluded.pages,
			total_chunks=excluded.total_chunks,
			total_words=excluded.total_words,
			categories=excluded.categories,
			data=excluded.data
	`, siteID, idx.Version, idx.CrawledAt.Format(time.RFC3339), idx.Pages, idx.TotalChunks, idx.TotalWords, string(categoriesJSON), data)
	if err != nil {
		return fmt.Errorf("insert index: %w", err)
	}

	return nil
}

func (s *SQLiteStore) LoadIndex(siteID string) (*types.SiteIndex, error) {
	var data []byte
	err := s.db.QueryRow("SELECT data FROM indexes WHERE site_id = ?", siteID).Scan(&data)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("query index: %w", err)
	}

	var idx types.SiteIndex
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, fmt.Errorf("unmarshal index: %w", err)
	}

	return &idx, nil
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}
