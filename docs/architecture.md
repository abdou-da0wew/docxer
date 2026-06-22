# Architecture

Docxer is built using SMO (Scoped Modular Orchestration), which enforces strict layered isolation: scopes are self-contained, mergers coordinate across scopes, flows orchestrate business journeys, and strappers initialize only at boot.

## Directory Layout

```
.
├── cmd/
│   ├── mcp/          main.go      -- MCP server entry point
│   ├── tester/       main.go      -- Interactive TUI test runner
│   ├── serve/        main.go      -- HTTP dashboard server
│   └── index/        main.go      -- Index management CLI
├── core/
│   ├── config/       config.go    -- Dual config loading and types
│   └── types/        types.go     -- Shared domain types
├── scopes/
│   ├── doc.crawler/               -- HTTP fetching, rate limiting
│   ├── doc.discovery/             -- 6 site discovery plugins
│   ├── doc.extractor/             -- HTML parsing + chunking
│   ├── doc.indexer/               -- TF-IDF vector index
│   ├── doc.searcher/              -- Cosine similarity + AI search
│   └── doc.storage/               -- JSON flat file + SQLite backends
├── mergers/
│   ├── crawl-discover.go          -- Discovery + Crawl coordination
│   ├── index-page.go              -- Extract + Index pipeline
│   └── search-query.go            -- Search + AI synthesis wiring
├── flows/
│   ├── crawl-site.go              -- Full crawl orchestration
│   ├── reindex-site.go            -- Re-index orchestration
│   └── full-workflow.go           -- Crawl + index composed
├── strappers/
│   └── bootstrap.go               -- Boot-time initialization
├── pkg/
│   └── mcp/          server.go    -- MCP tool registrations and handlers
├── tests/
│   └── runner/                    -- 4-tier test harness with TUI
├── scripts/                       -- deploy scripts, systemd units
├── install/                       -- install.sh, install.ps1
└── Makefile                       -- build, test, lint targets
```

## Core Data Types

All types are defined in `core/types/types.go`:

```go
type SiteConfig struct {
    Name            string   `json:"name"`
    SitemapURL      string   `json:"sitemap_url,omitempty"`
    BaseURL         string   `json:"base_url,omitempty"`
    URLFilter       string   `json:"url_filter,omitempty"`
    Category        string   `json:"category,omitempty"`
    DiscoverMethod  string   `json:"discover_method,omitempty"`
    PagePath        string   `json:"page_path,omitempty"`
}

type Page struct {
    URL        string   `json:"url"`
    Title      string   `json:"title"`
    Content    string   `json:"content"`
    Headings   []string `json:"headings,omitempty"`
}

type Chunk struct {
    ID        string  `json:"id"`
    PageURL   string  `json:"page_url"`
    Heading   string  `json:"heading"`
    Content   string  `json:"content"`
    WordCount int     `json:"word_count"`
}

type SiteIndex struct {
    SiteID    string               `json:"site_id"`
    Pages     map[string][]Chunk   `json:"pages"`
    TFIDF     *TFIDFIndex          `json:"tfidf,omitempty"`
}

type TFIDFIndex struct {
    Vocabulary     map[string]float64    `json:"vocabulary"`
    DocCount       int                   `json:"doc_count"`
    Ngrams         []string              `json:"ngrams,omitempty"`
    DocVectors     map[string]map[string]float64 `json:"doc_vectors"`
    Norms          map[string]float64              `json:"norms,omitempty"`
}
```

## Data Flow

### Crawl Pipeline

```
User command / MCP tool
       |
       v
  Flow (flows/crawl-site.go)
       |
       v
  Merger (crawl-discover.go)
       |
       +---> Scope: doc.discovery ---> Discovery plugin (sitemap/html/etc)
       |            |
       |            v
       |        URL list
       |
       +---> Scope: doc.crawler ---> HTTP fetcher
       |            |
       |            v
       |        Raw HTML pages
       |
       v
  Merger (index-page.go)
       |
       +---> Scope: doc.extractor ---> goquery parse, heading chunking
       |            |
       |            v
       |        Chunks
       |
       +---> Scope: doc.indexer ---> TF-IDF build, norm precompute
       |            |
       |            v
       |        SiteIndex
       |
       v
  Scope: doc.storage ---> Save to disk (JSON files or SQLite)
```

### Search Pipeline

```
MCP tool call (docs_search / docs_ai_search)
       |
       v
  Merger (search-query.go)
       |
       +---> Scope: doc.searcher ---> cosine similarity scoring
       |            |
       |            v
       |        Ranked Chunks
       |
       +---> (optional) Scope: doc.searcher ---> AI synthesis
       |            |
       |            v
       |        LLM query with context
       |
       v
  Return SearchResult
```

## SMO Invariants

1. **Isolation Invariant**: Scopes never import from other scopes. The only cross-scope communication is through mergers.
2. **Stateless Invariant**: Mergers and flows are stateless pure functions. They receive input, produce output, hold no state.
3. **Bootstrap Invariant**: Strappers execute only in `main()`, never in request handlers or tool calls.

## SMO Violations That Are NOT Present

- No scope imports another scope's package
- No merger contains business logic (it coordinates only)
- No merger or flow uses a class or holds state
- No strapper is called at runtime
- All I/O goes through connectors, not managers

## Storage Layout

### JSON (default)

```
data/
├── sites.json               -- Site registry
├── <site-id>/
│   ├── index.json           -- Per-site TF-IDF index
│   └── pages/
│       ├── <url-hash>.json   -- One file per page
│       └── ...
```

### SQLite

A single `docxer.db` file with FTS5 virtual tables:

```sql
CREATE TABLE sites (
    id TEXT PRIMARY KEY,
    name TEXT, sitemap_url TEXT, url_filter TEXT,
    discover_method TEXT, page_path TEXT, base_url TEXT,
    created_at TEXT, last_crawled_at TEXT, last_indexed_at TEXT
);

CREATE TABLE pages (
    id TEXT, site_id TEXT, url TEXT UNIQUE, title TEXT,
    word_count INTEGER, created_at TEXT, PRIMARY KEY(id, site_id)
);

CREATE TABLE chunks (
    id TEXT PRIMARY KEY, site_id TEXT, page_url TEXT,
    heading TEXT, content TEXT, word_count INTEGER
);

CREATE VIRTUAL TABLE chunks_fts USING fts5(
    content, heading, content='chunks', content_rowid='rowid'
);

CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT);
```

## Index Strategy

The TF-IDF index is built per-site:

- **TF** (term frequency): log-normalized `1 + log(tf)`
- **IDF** (inverse document frequency): `log(N / df)` with `+1` smoothing
- **Score**: cosine similarity with BM25-style saturation
- **Norms**: precomputed `sqrt(sum(w^2 * idf^2))` per document for fast queries, stored in `TFIDFIndex.Norms`

When a search query arrives, the searcher:
1. Tokenizes the query (same Unicode-rune-based tokenizer used during indexing)
2. Computes the query vector (TF-IDF weights)
3. Computes cosine similarity against all document vectors using precomputed norms
4. Returns top-N results sorted by score

## Discovery Plugin Architecture

Each discovery plugin implements the `Discoverer` interface:

```go
type Discoverer interface {
    Discover(ctx context.Context, cfg coretypes.SiteConfig) ([]string, error)
}
```

Six implementations are registered in `doc.discovery/discovery.go` via a plugin registry. The `IndexSite` merger selects the correct plugin based on `SiteConfig.DiscoverMethod` or auto-detects from the URL structure.
