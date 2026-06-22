# Configuration

Docxer uses a dual config system: a global config at `~/.doc/config.json` and an optional local override at `.doc/config.json` in the project directory. Local values merge over global values.

## Config File Anatomy

```json
{
  "data_dir": "/home/user/.docxer/data",
  "storage": "json",
  "log": {
    "level": "info",
    "format": "text"
  },
  "mcp": {
    "host": "localhost",
    "port": 8080
  },
  "crawler": {
    "max_concurrency": 4,
    "rate_limit": 5,
    "request_timeout": 30,
    "max_pages": 1000,
    "user_agent_rotation": true
  },
  "ai": {
    "api_key": "",
    "model": "gpt-4o-mini",
    "base_url": "https://api.openai.com/v1",
    "temperature": 0.3,
    "max_tokens": 2048
  },
  "sites": [
    {
      "name": "Go Standard Library",
      "sitemap_url": "https://golang.org/sitemap.xml",
      "url_filter": "^/pkg/",
      "category": "stdlib",
      "page_path": "/pkg/"
    }
  ]
}
```

## Field Reference

### Root

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `data_dir` | string | `~/.docxer/data` | Directory for all persistent data |
| `storage` | string | `"json"` | Backend: `"json"` (flat files) or `"sqlite"` |
| `log.level` | string | `"info"` | Log level: `debug`, `info`, `warn`, `error` |
| `log.format` | string | `"text"` | Log format: `text` or `json` |

### MCP Server

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `mcp.host` | string | `"localhost"` | HTTP server bind host |
| `mcp.port` | int | `8080` | HTTP server port |

### Crawler

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `crawler.max_concurrency` | int | `4` | Maximum concurrent HTTP requests |
| `crawler.rate_limit` | int | `5` | Requests per second |
| `crawler.request_timeout` | int | `30` | HTTP request timeout in seconds |
| `crawler.max_pages` | int | `1000` | Maximum pages per site crawl |
| `crawler.user_agent_rotation` | bool | `true` | Rotate User-Agent strings |

### AI Search

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `ai.api_key` | string | `""` | API key for AI synthesis (env: `DOCXER_AI_API_KEY`) |
| `ai.model` | string | `"gpt-4o-mini"` | Model name for AI queries |
| `ai.base_url` | string | `"https://api.openai.com/v1"` | OpenAI-compatible endpoint |
| `ai.temperature` | float | `0.3` | LLM temperature for search synthesis |
| `ai.max_tokens` | int | `2048` | Max tokens in AI response |

## Config Resolution Precedence

Docxer loads config in this order, with later sources overriding earlier ones:

1. **Compiled defaults** -- hardcoded defaults in `core/config/config.go`
2. **Global config** -- `~/.doc/config.json` (optional)
3. **Local config** -- `.doc/config.json` in CWD (optional)
4. **Legacy fallback** -- `config/config.json` relative to CWD (optional, deprecated)
5. **Environment variables** -- `DOCXER_*` env vars

Missing files are silently skipped. If both global and local exist, local merges over global.

## Environment Variables

All config fields can be set via environment variables:

```
DOCXER_DATA_DIR=/var/docxer/data
DOCXER_STORAGE=sqlite
DOCXER_LOG_LEVEL=debug
DOCXER_LOG_FORMAT=json
DOCXER_AI_API_KEY=sk-...
DOCXER_AI_MODEL=claude-3-haiku-20240307
DOCXER_AI_BASE_URL=https://api.anthropic.com/v1
```

Env vars take the highest precedence and override any config file value.

## Example: SQLite Storage

```json
{
  "data_dir": "/var/docxer/data",
  "storage": "sqlite",
  "crawler": {
    "max_concurrency": 8,
    "rate_limit": 20
  }
}
```

SQLite uses FTS5 for full-text search. Schema includes `sites`, `pages`, `chunks`, and `meta` tables.

## Example: Multiple Sites

```json
{
  "data_dir": "/home/user/docxer-data",
  "sites": [
    {
      "name": "Go Standard Library",
      "sitemap_url": "https://golang.org/sitemap.xml",
      "url_filter": "^/pkg/"
    },
    {
      "name": "Go Blog",
      "sitemap_url": "https://go.dev/sitemap.xml",
      "url_filter": "^/blog/"
    },
    {
      "name": "Internal API Docs",
      "base_url": "https://internal.example.com/docs",
      "discover_method": "html",
      "page_path": "/docs/"
    }
  ]
}
```

## Config in Code

The config is loaded and managed by `core/config/config.go`:

```go
import "docxer/core/config"

cfg, err := config.Load()
if err != nil {
    log.Fatal(err)
}

// Access merged config values
fmt.Println(cfg.DataDir)
fmt.Println(cfg.Crawler.MaxConcurrency)
fmt.Println(cfg.AI.Model)
```

The `Load()` function handles the precedence chain and returns a fully merged `Config` struct.
