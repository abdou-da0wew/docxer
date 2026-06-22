# Usage

Docxer provides four binaries (`docxer-mcp`, `docxer-tester`, `docxer-serve`, `docxer-index`) and 14 MCP tools accessible via any MCP-compatible AI client.

## Command-Line Interface

### docxer-mcp

The primary binary for site management and search.

```bash
# Register a new documentation site
docxer-mcp add "My Project Docs" \
  --sitemap https://example.com/sitemap.xml \
  --filter "^/docs/" \
  --category "guides"

# List all registered sites
docxer-mcp list

# Get site details
docxer-mcp get "My Project Docs"

# Remove a site and all indexed data
docxer-mcp remove "My Project Docs"

# Crawl a site (fetch pages)
docxer-mcp crawl "My Project Docs" \
  --concurrency 4 \
  --rate-limit 10 \
  --timeout 30

# Re-index a site (extract + chunk + vectorize)
docxer-mcp index "My Project Docs" \
  --chunk-size 500

# Re-index all sites
docxer-mcp index --all

# Full workflow: crawl + index in one step
docxer-mcp update "My Project Docs"

# Search (raw results)
docxer-mcp search "query string" \
  --site "My Project Docs" \
  --limit 20

# AI summary of results
docxer-mcp summary "query string" \
  --site "My Project Docs"

# AI answer from documentation
docxer-mcp answer "How do I configure X?"

# Find cross-topic connections
docxer-mcp connect "authentication" "authorization"

# Deep understand a topic
docxer-mcp understand "rate limiting"

# Show overall status
docxer-mcp status

# Start MCP server
docxer-mcp serve
```

### docxer-index

Specialized index management with progress bar.

```bash
# Build and search index offline
docxer-index --data-dir /var/docxer/data
```

### docxer-serve

HTTP dashboard for monitoring and administration.

```bash
docxer-serve --addr :8080 --data-dir /var/docxer/data
```

Opens a web UI at `http://localhost:8080` with site status, index stats, and search playground.

### docxer-tester

Interactive TUI test runner. See [Tester TUI](tester.md).

```bash
docxer-tester
```

## MCP Tools (14 tools, prefix `docs_`)

All tools follow JSON-RPC 2.0 over stdio and are invoked by your AI client, not directly.

### Discovery

| Tool | Description |
|------|-------------|
| `docs_list_sites` | List all configured sites with metadata |
| `docs_get_site` | Get full site configuration and crawl stats |
| `docs_add_site` | Register a new site for crawling |
| `docs_remove_site` | Remove a site and all its indexed data |
| `docs_crawl_site` | Trigger a full crawl and re-index |
| `docs_index_site` | Extract, chunk, and vectorize a site |

### Search

| Tool | Description |
|------|-------------|
| `docs_search` | Ranked search results across sites |
| `docs_search_site` | Search within a single site |
| `docs_ai_search` | AI-synthesized answer from docs |
| `docs_ai_search_site` | AI answer scoped to one site |

### Browse

| Tool | Description |
|------|-------------|
| `docs_status` | Overall server and index statistics |
| `docs_list_pages` | Paginated page listing for a site |
| `docs_get_page` | Page metadata with chunk headings |

### Maintenance

| Tool | Description |
|------|-------------|
| `docs_reindex` | Full re-index of all sites |

## Discovery Methods

Docxer supports 6 discovery methods for finding documentation pages:

| Method | Plugin | Description |
|--------|--------|-------------|
| `sitemap` | SitemapDiscovery | Parse `sitemap.xml` for page URLs |
| `html` | HTMLDiscovery | Walk `<a>` links from a starting page |
| `readthedocs` | ReadTheDocsDiscovery | RTD-specific URL structure |
| `docusaurus` | DocusaurusDiscovery | Docusaurus sidebar-based discovery |
| `gitbook` | GitBookDiscovery | GitBook space discovery |
| `mkdocs` | MkDocsDiscovery | MkDocs navigation discovery |

## AI Search Modes

When using `docs_ai_search` or `docs_ai_search_site`, the AI synthesis supports these modes:

| Mode | Behavior |
|------|----------|
| `results` | Ranked chunks with relevance scores |
| `summary` | AI-generated summary of top results |
| `answer` | Direct answer synthesized from documentation |
| `connections` | Cross-topic relationship analysis |
| `understand` | Deep explanation with examples |

The AI search uses a configurable LLM endpoint (OpenAI-compatible API) specified in the config under `ai.base_url`, `ai.model`, and `ai.api_key`.

## Environment Variables

| Variable | Overrides config field |
|----------|----------------------|
| `DOCXER_DATA_DIR` | `data_dir` |
| `DOCXER_CONFIG` | Config file path |
| `DOCXER_AI_API_KEY` | `ai.api_key` |
| `DOCXER_AI_MODEL` | `ai.model` |
| `DOCXER_AI_BASE_URL` | `ai.base_url` |
| `DOCXER_LOG_LEVEL` | `log.level` |
| `DOCXER_LOG_FORMAT` | `log.format` |
