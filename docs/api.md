# MCP API Reference

Docxer exposes 14 tools via the Model Context Protocol (JSON-RPC 2.0 over stdio). All tools are prefixed with `docs_`.

## Connection

Run the server:

```bash
docxer-mcp serve
```

Configure your AI client's MCP settings:

```json
{
  "mcpServers": {
    "docxer": {
      "command": "/usr/local/bin/docxer-mcp",
      "args": ["serve"],
      "env": {
        "DOCXER_DATA_DIR": "/home/user/docxer-data"
      }
    }
  }
}
```

## Tool Reference

### docs_list_sites

List all registered documentation sites.

**Parameters**: none

**Response**:
```json
[
  {
    "id": "abc123",
    "name": "Go Standard Library",
    "category": "stdlib",
    "pages_count": 142,
    "chunks_count": 1846,
    "last_indexed_at": "2026-06-20T14:30:00Z"
  }
]
```

### docs_get_site

Get full configuration and stats for a specific site.

**Parameters**:
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `site_id` | string | yes | Site ID returned from `docs_list_sites` |

**Response**: Full `SiteConfig` object with `pages_count`, `chunks_count`, `last_indexed_at`, `last_crawled_at`.

### docs_add_site

Register a new documentation site for crawling and indexing.

**Parameters**:
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | yes | Human-readable site name |
| `sitemap_url` | string | no | URL to sitemap.xml |
| `base_url` | string | no | Base URL for non-sitemap discovery |
| `url_filter` | string | no | Regex pattern to filter discovered URLs |
| `category` | string | no | Optional grouping category |
| `discover_method` | string | no | One of: `sitemap`, `html`, `readthedocs`, `docusaurus`, `gitbook`, `mkdocs` |
| `page_path` | string | no | URL path prefix (e.g. `/docs/`) |

**Response**: The created site config with generated `id`.

### docs_remove_site

Remove a site and all its indexed data.

**Parameters**:
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `site_id` | string | yes | Site ID to remove |

**Response**: `{ "status": "removed" }`

### docs_crawl_site

Trigger a full crawl and re-index of a site.

**Parameters**:
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `site_id` | string | yes | Site ID to crawl |

**Response**: `{ "status": "started", "site_id": "abc123" }`

The crawl runs in the background. Check site config `last_indexed_at` for completion.

### docs_index_site

Extract, chunk, and vectorize a specific site without crawling.

**Parameters**:
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `site_id` | string | yes | Site ID to index |

**Response**: `{ "status": "indexing", "site_id": "abc123" }`

### docs_search

Search across all indexed sites with ranked results.

**Parameters**:
| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `text` | string | yes | -- | Search query |
| `limit` | number | no | 10 | Max results (1-50) |
| `offset` | number | no | 0 | Pagination offset |
| `site_id` | string | no | -- | Scope to one site |
| `category` | string | no | -- | Filter by category |

**Response**:
```json
{
  "results": [
    {
      "score": 0.89,
      "chunk_id": "chunk_001",
      "page_url": "https://example.com/docs/http",
      "heading": "Handler Interface",
      "content": "The Handler interface...",
      "site_name": "Go Standard Library"
    }
  ],
  "total": 47
}
```

### docs_search_site

Search within a single site. Same parameters as `docs_search` with `site_id` required.

### docs_ai_search

Search with AI-powered synthesis. Returns a natural language answer.

**Parameters**:
| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `text` | string | yes | -- | Search query |
| `site_id` | string | no | -- | Scope to one site |
| `category` | string | no | -- | Filter by category |
| `limit` | number | no | 5 | Context chunks (1-10) |
| `style` | string | no | `balanced` | Answer style: `balanced`, `concise`, `detailed`, `code` |

**Response**:
```json
{
  "answer": "The Handler interface in Go is defined as...",
  "sources": [
    {
      "page_url": "https://example.com/docs/http",
      "heading": "Handler Interface",
      "score": 0.89
    }
  ]
}
```

### docs_ai_search_site

AI search scoped to a single site. Same as `docs_ai_search` with `site_id` required.

### docs_status

Get overall server and index statistics.

**Parameters**: none

**Response**:
```json
{
  "version": "1.0.0",
  "uptime_seconds": 86400,
  "total_sites": 3,
  "total_pages": 412,
  "total_chunks": 5230,
  "total_words": 1250000,
  "storage_backend": "json"
}
```

### docs_list_pages

List pages for a site with pagination.

**Parameters**:
| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `site_id` | string | yes | -- | Site ID |
| `limit` | number | no | 20 | Max pages (1-100) |
| `offset` | number | no | 0 | Pagination offset |

**Response**: Array of pages with `url`, `title`, `word_count`, `chunk_count`.

### docs_get_page

Get page metadata and chunk headings.

**Parameters**:
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `url` | string | yes | Page URL |
| `site_id` | string | no | Scope to one site |

**Response**: Page with title, chunk headings, word count.

### docs_reindex

Full re-index of all sites. Re-extracts, re-chunks, and rebuilds all TF-IDF vectors.

**Parameters**: none

**Response**: `{ "status": "reindexing", "sites_queued": 3 }`

## Error Format

All errors follow this structure:

```json
{
    "code": "SITE_NOT_FOUND",
    "message": "Site with ID 'xyz' not found"
}
```

Error codes: `SITE_NOT_FOUND`, `CRAWL_FAILED`, `INDEX_FAILED`, `SEARCH_ERROR`, `AI_UNAVAILABLE`, `VALIDATION_ERROR`, `INTERNAL_ERROR`.
