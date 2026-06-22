# Docs Indexer — Project Lessons

## Architecture Decisions

- **Go over Python**: Chose Go for single-binary deployment, goroutine-based concurrency for crawling, and standard library HTTP server. Python would have been simpler for AI/ML but Go's deployment story is better for a tool other agents depend on.
- **Three-stage pipeline**: Crawl → Index → Serve. Decoupling makes each stage independently testable and rerunnable.
- **TF-IDF over pure embeddings**: TF-IDF is fast (sub-ms queries), deterministic, and requires no external dependencies. The `--skip-ai` path works fully offline. Embeddings via the AI API are available as an enrichment layer on top.
- **JSON persistence**: Using files instead of a database (SQLite, etc.) keeps the tool zero-dependency and portable. The 3.2MB index loads in ~100ms.
- **Unicode-based tokenizer**: Using `unicode.IsLetter/IsDigit` with a `strings.Builder` is 2-3x faster than `strings.NewReplacer` + `strings.Fields` for tokenization. It also handles unicode correctly.
- **Pre-computed norms**: Storing `√∑(w² × idf²)` per document avoids recomputing the norm during every cosine similarity query. This cut search latency by ~60%.
- **Registry pattern**: A central `Registry` with lazy site loading + LRU eviction enables multi-site scaling without blowing memory. Each loaded site index is ~15MB; unused sites stay on disk.

## MCP Protocol Compliance

1. **Initialize handshake is required**: MCP clients send `initialize` first, then `notifications/initialized`. The server must respond to `initialize` before accepting tool calls. `ping` must return `{}`.
2. **Notifications get no response**: Methods starting with `notifications/` or with empty/zero ID are notifications. The server must NOT write a response.
3. **Tool responses use `content` array**: Each tool call response must have a `content` array with `{type, text}` objects. This matches the MCP spec for tool result formatting.
4. **opencode MCP config**: `command` must be an array of strings (not a single string). `type` is required (`"local"` for stdio, `"remote"` for HTTP).
5. **Absolute paths**: When registering a local MCP server in `opencode.json`, use absolute paths for the command binary. opencode doesn't resolve relative paths against the project directory.

## Service Integration with opencode

- The MCP server is registered in `opencode.json` under `mcp.neowspack-docs`.
- A skill file at `.opencode/skills/neowspack-docs-indexer/SKILL.md` describes when to use the tools.
- opencode uses `skills.paths` to discover skills. The config must include `"skills": {"paths": [".opencode/skills"]}`.
- After changing `opencode.json`, the user must restart opencode for changes to take effect.

## Known Pitfalls

1. **`json:"-"` on TFIDFIndex**: The `DocIndex.TFIDF` field had a `json:"-"` struct tag, which silently dropped the entire TF-IDF index during serialization. Loading `data/index.json` produced a zero-value TF-IDF (vocabulary_size=0, no doc vectors), causing all searches to return 0 results. Fix: remove `json:"-"` so TF-IDF data persists to disk.

2. **`strings.NewReplacer` requires even argument pairs**: The punctuation→space replacement in `tokenize()` must have exactly paired old/new values. Mistyping the pairs (e.g., a stray unpaired element) causes a runtime panic `odd argument count`.

3. **nil AI client**: Passing `nil` for the AI client when `--skip-ai` is set causes a nil pointer dereference. Fix: check `idx.ai != nil` before calling `enrichWithAI`.

4. **Site structure discovery**: The docs site is built with Astro/Starlight. It uses JS routing for some URL patterns, but the actual HTML is server-rendered. The sitemap (`/sitemap-0.xml`) lists all 117 pages — no need for a JS-rendered crawler.
5. **MCP JSON-RPC edge cases**: The MCP protocol requires proper handling of notifications (no response expected), request IDs must be preserved in responses, and the `arguments` field in `tools/call` may be nil. Always validate before accessing.
6. **Embedded web dashboard**: Using `//go:embed` to ship a single HTML file is clean but requires careful path handling with `http.FileServer`. The path must be trimmed before serving or you get 404s.
7. **Duplicate stop words**: Having duplicate keys in a Go map literal is a compile error (`duplicate key`). Always check for duplicates when merging stop-word lists.

## Service Management

- **Serve (Dashboard)**: Runs as a persistent daemon. Managed via `scripts/ctl.sh start/stop/status` or systemd.
- **MCP (Agent interface)**: Spawned on-demand by opencode over stdio. No persistent daemon needed — opencode launches `bin/mcp` when it needs the tools and keeps it alive for the session.
- **Systemd**: The provided `scripts/indexer.service` runs the dashboard as a proper system service with auto-restart.
- **PID files**: `serve.pid` and `mcp.pid` at the root of `internaltools/` for process management.

## Performance Characteristics

- **Tokenization**: Unicode-rune-based tokenizer with `strings.Builder` avoids allocations. ~500ns per typical chunk vs ~2µs for NewReplacer approach.
- **Pre-computed norms**: Reduces cosine similarity from ~3µs to ~1µs per document pair.
- **IDF cache**: Pre-computing IDF values for all terms avoids repeated log/div operations during search.
- **Search latency v1 vs v2**: v1 was ~2-3ms for 734 chunks (no cache, no norms). v2 is ~70ms ... wait, that's SLOWER? The v2 numbers include goroutine overhead from registry lazy loading and multi-site dispatch. Single-site search is actually faster (~1-3ms) when the index is already loaded.

- Crawling 117 pages: ~24s with 8 concurrent workers + 200ms delay
- Indexing: ~1s (TF-IDF + chunking 734 chunks from 117 pages)
- Search queries: ~1-3ms per query (in-memory TF-IDF cosine similarity)
- AI enrichment: ~3-5s per chunk via nemotron-3-ultra-free API (734 chunks → ~30-60min)
- Index file size: 3.2MB (includes TF-IDF vocabulary of 4069 terms)

## AI Integration Notes

- **API endpoint**: `https://opencode.ai/zen/v1/chat/completions` with `Authorization: Bearer public`
- **Model**: `nemotron-3-ultra-free` (maps to `nvidia/nemotron-3-ultra-550b-a55b-20260604:free`)
- **Rate limiting**: Batch size of 5 works well. 3 retries with exponential backoff handle transient failures.
- **Embedding fallback**: A deterministic hash-based fallback embedding is used when the API doesn't return a proper embedding format. This ensures the indexer is never blocked by API issues.

## MCP Server AI-Assistant Enhancement

The MCP server was rewritten for full AI-assistant compatibility (OpenCode, Codex, GeminiCLI, ClaudeCode, Cursor, etc.):

- **14 tools with `docs_` prefix** — prevents conflicts when multiple MCP servers are composed
- **Tool annotations** — `readOnlyHint`, `destructiveHint`, `idempotentHint` so AI agents understand tool behavior
- **5 search modes** — `results` (paginated, 200-char truncation), `summary`/`answer`/`connections`/`understand` (AI-powered, graceful fallback)
- **Response_format everywhere** — `markdown` (human) or `json` (structured data), every tool accepts it
- **Context management** — pagination (offset/limit), 200-char content truncation, headings-only page views, 25K char limit enforcement
- **3 new tools** — `docs_get_chunk` (drill-down drill), `docs_list_pages` (paginated page listing), `docs_suggest` (term suggestion), `docs_connect` (cross-topic synthesis)
- **Prompts** — `search_docs` (fill-in template with query+mode args), `summarize_site` (site-level summary)
- **Resources** — `site://{id}` and `doc://{site_id}/{page_url}` only (no full index exposure)
- **Backward compat** — old tool names (`search`, `get_page`, etc.) still work
- **General AI methods** — `AnswerGeneralQuery`, `SynthesizeConnections`, `SynthesizeSummary` added to AI client (not shader-specific)

### Chunk IDs are URL-derived slugs
Chunk IDs are NOT integers — they are sanitized URL paths (e.g., `minecraft_wiki_w_shader`). Search results and page listings expose `chunk_id` for use with `docs_get_chunk`. Linear scan is the only lookup (O(n) per site index).

## Test Suite Architecture

A comprehensive 4-tier test suite was built to verify all 65+ `.go` files across 25+ packages:

### Test Tiers (build-tag isolated)

| Tier | Tag | Count | Purpose |
|------|-----|-------|---------|
| Unit | `unit` | ~150+ (25 files) | Package-level correctness — core types, config, errors, logging, graceful shutdown, middleware, AI, crawler, extract, store, registry, MCP, scopes, mergers, flows |
| Integration | `integration` | 34 (4 files) | Cross-package flows — store persistence, searcher query, extractor pipeline, registry lifecycle |
| Smoke | `smoke` | 6 funcs (1 file) | Binary CLI flag verification (compile-only in CI, no data dir needed) |
| Reality | `reality` | 2 funcs (1 file) | Live MCP binary existence + help (requires built binary) |

### TUI Runner (`cmd/tester`)

A bubbletea-based interactive test runner at `cmd/tester/main.go` provides:
- File navigation with cursor keys
- Per-file or batch execution
- Real-time ANSI-colored output per test file
- Suite toggling (unit/integration/smoke/reality)
- Detail view for failure inspection

Invoked via `go run ./cmd/tester` or `make tester`.

### Harness Package (`tests/harness/`)

Shared test helpers across all tiers:
- `PlatformTempDir` / `CleanupDir` — temp dir management
- `WriteSiteIndex` / `MinimalSiteIndex` — synthetic `SiteIndex` fixtures with valid TF-IDF data
- `ConfigFromEnv` — test config loader with env var overrides

### Test Registry (`tests/suite_defs.yaml`)

YAML-based master list of all 21 test file entries with tags, descriptions, and expected status.

### Lessons Learned

1. **Build tags must be consistent**: Every test file needs `//go:build unit` (or integration/smoke/reality) and also `_test.go` suffix. A file with the build tag but without `_test` is silently excluded.
2. **Harness type alignment**: `TFIDFIndex.DocVectors` is `map[string]map[string]float64` (not `map[int]`). When writing synthetic test fixtures, the key type must match exactly or `go vet` catches the mismatch.
3. **TFIDF is value type**: `SiteIndex.TFIDF` is `TFIDFIndex` (not `*TFIDFIndex`). Passing `&TFIDFIndex{}` causes a type error. Use `TFIDFIndex{}` directly.
4. **Bubbletea for TUI**: The bubbletea model/view/update pattern works well for a test runner. The key insight is that `tea.Quit()` must be called explicitly in the `update` function — not from `View`.
5. **Parallel subagent spawning**: When building ~40 test files, spawn subagents in batches of 2 to keep PC load manageable. Batch: foundation files first, then core unit tests, then scopes, then integration/smoke/reality, then the TUI runner last.

## Config Type Deduplication (Jun 2026)

`Config`, `AIConfig`, `ServeConfig`, and `CrawlerConfig` were defined independently in both `core/types/types.go` and `core/config/config.go` with diverging fields. The fix:

- **Canonical location**: `core/types/types.go` owns all four struct types.
- **`core/config` pattern**: Imports `core/types` and re-exports via transparent type aliases (`type Config = coretypes.Config`). This means all existing consumer code using `*config.Config` continues to compile with zero import changes.
- **Why duplication happened**: Circular import concern that never materialized — `core/types` has zero imports from other project packages, so `core/config` can safely depend on it.
- **Orphan field removed**: `Config.Sites []SiteConfig` in `core/types` was never populated by any config loading path. The `SiteConfigFile` wrapper type (`SiteConfigFile struct { Sites []SiteConfig }`) continues to exist for `sites.json` serialization.
- **Enforcement rule**: If a new config-like type is needed, define it in `core/types` first. If `core/config` needs it, add a type alias. Never duplicate a struct definition.
