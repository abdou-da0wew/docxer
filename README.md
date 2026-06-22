# NeowsPack Docs Indexer v2

Multi-site documentation indexer with MCP server, web dashboard, and CLI.
Built for AI coding agents to query any documentation semantically.

## Architecture

```
    AI Agent                     MCP Server (stdio)       Web Dashboard (:8080)
        │                              │                         │
        └──── JSON-RPC 2.0 ────────────┴────── HTTP/REST ────────┤
                                    │                            │
                              Registry (multi-site, LRU cache)
                                    │
                         Site Index (per-site: chunks +
                                    TF-IDF + pre-computed norms)
                                    │
                         Crawler │ Extractor │ AI (optional)
```

## Binaries

| Binary | Description |
|--------|-------------|
| `bin/mcp` | MCP server over stdio — connect AI agents directly |
| `bin/serve` | Web dashboard + REST API on `:8080` |
| `bin/ctl` | CLI management tool |
| `bin/crawl` | Crawl a site's documentation |
| `bin/index` | Build search index from crawled pages |

## Quick Start

```bash
# 1. Build everything
make build

# 2. Add a site
./bin/ctl sites add "My Docs" "https://example.com/sitemap.xml"

# 3. Crawl
./bin/ctl crawl my-docs

# 4. Index
./bin/ctl index my-docs

# 5. Start the dashboard
./bin/serve

# 6. OR start the MCP server (for AI agents)
./bin/mcp
```

## CLI Usage

```bash
$ ./bin/ctl sites list                    # List all indexed sites
$ ./bin/ctl sites add "Name" <sitemap>   # Add a new site
$ ./bin/ctl sites remove <id>            # Remove a site
$ ./bin/ctl crawl <site_id>              # Crawl a site
$ ./bin/ctl index <site_id> [--skip-ai]  # Build search index
$ ./bin/ctl search "query" [--site ID] [--limit N]  # Search
$ ./bin/ctl stats                        # Show global statistics
```

## MCP Server (for AI Agents)

Connect any AI agent via stdio JSON-RPC 2.0:

### Tools

| Tool | Params | Description |
|------|--------|-------------|
| `search` | `text`, `site_id?`, `category?`, `limit?` | Search documentation |
| `get_page` | `url`, `site_id?` | Get full page content |
| `list_sites` | — | List all indexed sites |
| `add_site` | `name`, `sitemap_url` | Add a site to index |
| `crawl_site` | `site_id` | Trigger crawl (background) |
| `remove_site` | `site_id` | Delete a site |
| `stats` | — | Global index statistics |

Example MCP call from an agent:

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "search",
    "arguments": {"text": "deferred lighting shadows", "limit": 5}
  }
}
```

## REST API (Dashboard)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/` | Redirects to dashboard |
| GET | `/api/v2/health` | Health check |
| GET | `/api/v2/stats` | Global statistics |
| GET | `/api/v2/sites` | List all sites |
| POST | `/api/v2/sites` | Add a site |
| DELETE | `/api/v2/sites/{id}` | Remove a site |
| POST | `/api/v2/sites/{id}/crawl` | Trigger crawl |
| POST | `/api/v2/sites/{id}/index` | Trigger indexing |
| POST | `/api/v2/search` | Search across sites |

## Configuration

Edit `config/config.json` or use environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `DATA_DIR` | `./data` | Data directory |
| `AI_BASE_URL` | `https://opencode.ai/zen/v1/chat/completions` | AI API endpoint |
| `AI_MODEL` | `nemotron-3-ultra-free` | AI model name |
| `AI_API_KEY` | `public` | API key |
| `SERVE_HOST` | `0.0.0.0` | Server bind address |
| `SERVE_PORT` | `8080` | Server port |

## Performance

- **Search latency**: ~70ms across 724 chunks / 3,242 vocabulary terms
- **Memory**: ~15MB per loaded site index
- **Cache**: LRU eviction keeps hot sites in memory (configurable via `cache_size`)
- **Crawling**: 117 pages in ~25s with 8 concurrent workers

## Data Storage

```
data/
├── sites.json              # Site registry
├── iris-shader-docs/       # Per-site directory
│   ├── pages/              # Raw crawled pages (JSON)
│   │   ├── shaders.properties_....json
│   │   └── ...
│   └── index.json          # Search index (TF-IDF + chunks + norms)
├── shader-doc-reference/   # Another site
│   └── ...
```
