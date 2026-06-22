# Dual Config System

Docxer uses a dual config file system: a global config that applies everywhere and a local config that overrides per-project. This keeps user-wide settings (API keys, default paths) separate from project-specific settings (site registrations, crawler limits).

## How It Works

```
1. Compiled defaults (core/config/config.go)
       |
       v
2. ~/.doc/config.json  (global, optional)
       |
       v  (merge: global fields override defaults)
3. ./.doc/config.json  (local, optional)
       |
       v  (merge: local fields override global)
4. config/config.json  (legacy fallback, optional, deprecated)
       |
       v  (merge: legacy overrides local if it exists)
5. DOCXER_* env vars
       |
       v
   Final Config
```

## Resolution Rules

- Each step reads and unmarshals JSON independently
- Missing files are silently skipped (no error)
- Local config fields merge **over** global fields at the top level
- Nested objects merge shallow (local `ai` replaces global `ai` entirely, not field-by-field)
- Arrays (like `sites`) are **replaced**, not appended. To add a site, include all desired sites in the local config.
- Environment variables override any config file value

## Global Config: `~/.doc/config.json`

Created once, shared across all projects:

```json
{
  "data_dir": "/home/user/.docxer/data",
  "storage": "json",
  "log": {
    "level": "info",
    "format": "text"
  },
  "ai": {
    "api_key": "sk-...",
    "model": "gpt-4o-mini",
    "base_url": "https://api.openai.com/v1"
  }
}
```

## Local Config: `.doc/config.json`

Per-project overrides. Only needs fields that differ from global:

```json
{
  "data_dir": "/home/user/projects/my-site/.docxer/data",
  "crawler": {
    "max_concurrency": 2,
    "rate_limit": 3
  },
  "sites": [
    {
      "name": "My Project Docs",
      "sitemap_url": "https://example.com/sitemap.xml",
      "url_filter": "^/docs/"
    }
  ]
}
```

## Merging Behavior

Given global config `~/.doc/config.json`:

```json
{
  "data_dir": "/home/user/.docxer/data",
  "log": { "level": "info", "format": "text" },
  "ai": { "api_key": "sk-global", "model": "gpt-4o" }
}
```

And local config `.doc/config.json`:

```json
{
  "log": { "level": "debug" },
  "ai": { "model": "claude-3-sonnet" }
}
```

Result after merge:

```json
{
  "data_dir": "/home/user/.docxer/data",
  "log": { "level": "debug", "format": "text" },
  "ai": { "api_key": "sk-global", "model": "claude-3-sonnet" }
}
```

Note: `log.level` was overridden locally but `log.format` was inherited from global. The `ai.api_key` was inherited from global while `ai.model` was overridden.

## Priority Example

Highest to lowest:

| Source | `data_dir` | `ai.model` | `log.level` |
|--------|-----------|------------|-------------|
| Default | `~/.docxer/data` | `gpt-4o-mini` | `info` |
| Global | `~/.docxer/data` | `gpt-4o` | `info` |
| Local | `/custom/path` | -- | `debug` |
| Env var `DOCXER_AI_MODEL=claude-3-haiku` | -- | `claude-3-haiku` | -- |
| **Final** | `/custom/path` | `claude-3-haiku` | `debug` |

## When to Use Each

**Global config** is for:
- AI API keys and endpoint URLs
- Default data directory
- Default crawler settings
- Default log preferences

**Local config** is for:
- Per-project site registrations (sites array is replaced, not merged)
- Per-project data directory (if you want isolated indexes)
- Per-project crawler limits (e.g., rate limit for internal vs external sites)
- Storage backend choice per project

## Environment Variables

| Env Var | Overrides |
|---------|-----------|
| `DOCXER_DATA_DIR` | Root `data_dir` |
| `DOCXER_STORAGE` | Root `storage` |
| `DOCXER_LOG_LEVEL` | `log.level` |
| `DOCXER_LOG_FORMAT` | `log.format` |
| `DOCXER_AI_API_KEY` | `ai.api_key` |
| `DOCXER_AI_MODEL` | `ai.model` |
| `DOCXER_AI_BASE_URL` | `ai.base_url` |

Env vars always win, regardless of what config files say.

## Legacy Fallback

If neither global nor local config exists, Docxer checks `config/config.json` relative to the current working directory. This path is deprecated and will be removed in a future version. Migrate to `.doc/config.json`.

## Config in Code

```go
import "docxer/core/config"

// Load merges global → local → env, returns final Config
cfg, err := config.Load()
if err != nil {
    log.Fatal(err)
}

// Access merged values
if err := cfg.Validate(); err != nil {
    log.Fatalf("invalid config: %v", err)
}
```

The `Load()` function is called once at startup in `cmd/mcp/main.go`, `cmd/serve/main.go`, and `cmd/index/main.go`. It handles the full precedence chain automatically.
