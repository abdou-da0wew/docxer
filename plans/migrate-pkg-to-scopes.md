---
name: "migrate-pkg-to-scopes"
description: >
  Migrate legacy pkg/ packages (ai, registry, mcp server) into SMO scopes/,
  mergers/, flows/, and strapper/ while removing all cross-dependencies
  between old pkg/ and new scopes/. This completes the SMO architecture
  migration that was partially done for crawler, extractor, and storage.
todos:
  fix-cross-dep: "Sever scopes/doc.storage dependency on pkg/extract by using scopes/doc.extractor directly"
  create-ai-scope: "Create scopes/doc.ai/ with AI client, TOON formatting, prompts, and connectors for HTTP transport"
  create-ai-connector: "Create scopes/doc.ai/connector.go as the I/O layer for AI HTTP calls"
  extract-constants: "Create scopes/doc.ai/ai.constants.go with all magic strings/nums from pkg/ai"
  create-site-scope: "Create scopes/doc.site/ with site CRUD, index load/save with LRU cache, stats aggregation"
  create-site-connector: "Create scopes/doc.site/site.connector.go for filesystem I/O (read/write index files, sites.json)"
  extract-registry-merger: "Migrate pkg/registry SearchAll and lookupChunk into mergers/search-registry.go"
  split-mcp-handlers: "Split pkg/mcp/server.go handlers into individual files in mergers/mcp/ or scopes/doc.mcp/"
  create-strapper: "Create strapper/ package that wires all scopes, mergers, and flows at boot"
  update-cmd-mcp: "Rewrite cmd/mcp/main.go to use strapper and scopes, remove pkg/ai and pkg/registry imports"
  update-cmd-ctl: "Rewrite cmd/ctl/main.go to use strapper and scopes, remove pkg/ai import"
  update-cmd-index-docs: "Rewrite cmd/index-docs/main.go to use scopes/doc.indexer directly, remove pkg/registry import"
  migrate-tests: "Migrate pkg/* tests to test against scopes/ equivalents"
  delete-old-pkgs: "Delete pkg/ai/, pkg/registry/, pkg/mcp/, pkg/extract/, pkg/crawler/, pkg/store/, pkg/types/ after nothing imports them"
  verify-build: "Run go vet, make test-all, and smoke test all 5 binaries"
mindset: >
  The old system is your safety net, not your enemy. Every migration step must
  keep the build green. Write characterization tests BEFORE touching the old
  pkg/mcp/server.go — they document what it currently does, not what it should do.
  Each pkg/ -> scopes/ migration is a swap: create the scope, update importers,
  verify tests pass, then delete the old pkg. The MCP server split is the highest
  risk item — do it last, after all scopes exist and are tested independently.
  Never migrate and delete in the same commit. When blocked on a refactor detail
  in a giant file (server.go), stub the dependency with a well-typed interface
  and keep moving; wire it in a dedicated todo. Every scope must be independently
  buildable before you touch its consumers.
---

## 1. CONTEXT & OBJECTIVE

### What we're doing

The Docxer codebase is being migrated to SMO (Scoped Modular Orchestration) architecture.
Some packages (`pkg/crawler/`, `pkg/extract/`, `pkg/store/`, `pkg/types/`) already have
corresponding scopes (`doc.crawler`, `doc.extractor`, `doc.storage`, `core/types`). Three
remain un-migrated:

1. **`pkg/ai/`** (730 lines) — AI client for LLM completions, embeddings, TOON formatting
2. **`pkg/registry/`** (484 lines) — Site registry with CRUD, LRU-cached index load/save, stats
3. **`pkg/mcp/server.go`** (2335 lines) — JSON-RPC 2.0 MCP protocol server with 14 tools, resources, prompts

Additionally, `scopes/doc.storage` still imports `pkg/extract` (a cross-dependency from new to old),
and there is no `strapper/` package.

### Success condition

- Every `pkg/` package is deleted.
- All functionality lives in `scopes/`, `mergers/`, `flows/`, or `strapper/`.
- All 5 binaries (`bin/crawl`, `bin/index`, `bin/serve`, `bin/mcp`, `bin/ctl`) build and pass `make test-all`.
- No cross-scope imports exist (scopes only import `core/`, not other scopes).
- `pkg/extract` dependency on old `doc.storage` is eliminated.

### Out of scope

- No new features. This is pure refactor/migration.
- No schema changes to `core/types/`.
- No changes to the dashboard UI (`web/`), CLI progress UI (`cli/`), or test runner (`tests/runner/`).
- No changes to the existing `scopes/doc.crawler`, `scopes/doc.discovery`, `scopes/doc.indexer`,
  `scopes/doc.searcher`, or `scopes/doc.extractor` unless they import `pkg/`.

---

## 2. ARCHITECTURE DECISION

### Target structure

```
project-root/
├── core/                          # Already done
│   ├── types/                     # Canonical types (already done)
│   ├── config/                    # Config loading + env overrides
│   ├── errors/                    # Error codes
│   ├── logging/                   # Structured logging
│   ├── graceful/                  # Signal handling
│   └── middleware/                # HTTP middleware
├── scopes/
│   ├── doc.crawler/               # Already done
│   ├── doc.discovery/             # Already done
│   ├── doc.extractor/             # Already done
│   ├── doc.indexer/               # Already done
│   ├── doc.searcher/              # Already done
│   ├── doc.storage/               # Already done — needs cross-dep fix
│   ├── doc.ai/                    # NEW — migrate from pkg/ai
│   │   ├── ai.go                  # Client struct, constructor, New()
│   │   ├── prompts.go             # Prompt templates (ShaderPrompt, GeneralPrompt, ...)
│   │   ├── toon.go                # TOON formatting + parsing
│   │   ├── connector.go           # HTTP connector (doRequest, retries, auth)
│   │   └── ai.constants.go        # Defaults and magic strings
│   ├── doc.site/                  # NEW — migrate from pkg/registry
│   │   ├── site.go                # Manager: CRUD, LRU cache, stats
│   │   ├── site.connector.go      # File I/O (read/write index.json, sites.json)
│   │   └── site.constants.go      # Cache defaults
│   └── doc.mcp/                   # NEW — migrated MCP handlers
│       ├── mcp.go                 # Server struct, Run loop, JSON-RPC dispatch
│       ├── tools.go               # Tool definitions + dispatch
│       ├── tool_search.go         # search tool + modes
│       ├── tool_site.go           # add_site, remove_site, crawl_site
│       ├── tool_get.go            # get_page, get_chunk
│       ├── tool_list.go           # list_sites, list_pages, list_categories
│       ├── tool_stats.go          # stats tool
│       ├── tool_suggest.go        # suggest tool
│       ├── tool_connect.go        # connect tool
│       ├── tool_ai_search.go      # ai_search tool
│       ├── resources.go           # resources/list + resources/read
│       ├── prompts.go             # prompts/list + prompts/get
│       └── mcp.constants.go       # Timeouts, version strings
├── mergers/
│   ├── merger.go                  # Package doc
│   ├── crawl-discover.go          # Existing
│   ├── index-page.go              # Existing — may need to drop pkg/extract dep
│   ├── search-query.go            # Existing
│   └── search-registry.go         # NEW — registry.SearchAll, category filtering
├── flows/                         # Existing (no changes)
├── strapper/                      # NEW
│   └── strapper.go                # single file: wire all scopes, mergers, flows
├── cmd/
│   ├── mcp/main.go                # Rewritten to use strapper
│   ├── serve/main.go              # Already uses scopes — verify
│   ├── ctl/main.go                # Rewritten to use strapper
│   └── index-docs/main.go         # Rewritten to use scopes directly
├── pkg/                           # DELETED after migration
└── tests/                         # Updated
```

### Key decisions

1. **New scope `doc.ai`** — The AI client is pure business logic (prompt construction, response
   parsing, content truncation) + an HTTP connector. SMO says: managers hold business rules,
   connectors do I/O. So `doc.ai` gets a manager (`ai.go`) and a connector (`connector.go`).

2. **New scope `doc.site`** — The registry's site CRUD and index load/save overlap with
   `doc.storage`, but the LRU cache and memory-backed index management are distinct
   responsibilities. `doc.storage` is a plain file store. `doc.site` is a cached, in-memory
   registry that wraps `doc.storage`. This separation avoids putting caching logic into storage.

3. **New scope `doc.mcp`** — The giant `server.go` (2335 lines) splits into one file per concern:
   run loop, tools (one file per logical group), resources, prompts, constants. Each file is
   under 200 lines. The MCP server depends only on `doc.site`, `doc.ai`, and `doc.storage`
   through their public interfaces — never directly on another scope's internals.

4. **No strapper until the end** — Strapper is a single boot-time wiring function. Create it
   last when all scopes exist and you know the exact constructor signatures.

5. **Phase ordering** — Fix cross-deps first (they block compilation), then create new scopes
   (no consumer depends on them yet), then update consumers, then delete old packages.

---

## 3. PHASING STRATEGY

### Phase 1: Fix cross-dep + extract constants (Days 1-2)
- `scopes/doc.storage` → use `scopes/doc.extractor` instead of `pkg/extract`
- Create `scopes/doc.ai/ai.constants.go` and `scopes/doc.site/site.constants.go` from extracted values

### Phase 2: Create scopes (Days 3-5)
- Create `scopes/doc.ai/` with all AI functionality
- Create `scopes/doc.site/` with site registry, LRU cache, index management
- Create `scopes/doc.mcp/` one file at a time

### Phase 3: Wire mergers + strapper (Days 6-7)
- Create `mergers/search-registry.go` for registry search functionality
- Create `strapper/strapper.go`
- Update all `cmd/` entry points

### Phase 4: Delete old pkg/ + fix tests (Days 8-10)
- Delete `pkg/ai/`, `pkg/registry/`, `pkg/mcp/`, `pkg/crawler/`, `pkg/extract/`, `pkg/store/`, `pkg/types/`
- Migrate all pkg/ tests to target scopes/
- Run full test suite

---

## 4. DETAILED TODO BREAKDOWN

---

### `fix-cross-dep` — Fix scopes/doc.storage dependency on pkg/extract

- **What:**
  - Modify `scopes/doc.storage/storage.go`: replace `import "github.com/neowspack/docxer/pkg/extract"`
    with `import docextractor "github.com/neowspack/docxer/scopes/doc.extractor"`.
  - In `ProcessPages()`: replace `extract.Page` / `extract.Heading` / `extract.ChunkByHeadings`
    with `docextractor.Page` / `docextractor.Heading` / `docextractor.ChunkByHeadings`.
  - Check `scopes/doc.extractor/extractor.go` for the exact public API signatures
    (it exports `FromHTML`, `ChunkByHeadings`, and types `Page`, `Heading`).

- **Verify:**
  - `go build ./scopes/doc.storage/...` succeeds.
  - `go vet ./scopes/doc.storage/...` passes.

- **Blockers:** None. This can be done immediately.

- **Risk:** LOW. `docextractor` was itself migrated from `pkg/extract` and has the same or
  superset of functionality. Confirm `ChunkByHeadings` and `Page`/`Heading` types match.

---

### `create-ai-scope` — Create scopes/doc.ai/ with AI client, prompts, TOON formatting

- **What:**
  - Create `scopes/doc.ai/ai.go`:
    - `Client` struct with fields: `baseURL`, `model`, `apiKey`, `httpClient`, `maxRetries`,
      `temperature`, `topP`, `maxTokens`, `presencePenalty`, `frequencyPenalty`.
    - `New(cfg coretypes.AIConfig) *Client` constructor.
    - Methods: `Summarize`, `BatchSummarize`, `AnswerShaderQuery`, `AnswerGeneralQuery`,
      `SynthesizeConnections`, `SynthesizeSummary`, `newRequest`.
    - Helper: `temp`, `maxTokens`, `truncate`.
  - Create `scopes/doc.ai/prompts.go`:
    - `shaderSystemPromptTOON`, `generalSystemPrompt`, `connectionSystemPrompt`, `summarySystemPrompt`.
    - `NewShaderPrompt(results, query string) string`.
  - Create `scopes/doc.ai/toon.go`:
    - `ToonAnswer` struct, `parseToonAnswer`, `formatToonAnswer`.
    - Helpers: `toonTable`, `toonSection`, `toonObject`, `needsQuote`, `escapeTOON`,
      `indentTOON`.
  - Create `scopes/doc.ai/connector.go`:
    - `doRequest(reqBody coretypes.ChatRequest, respBody *coretypes.ChatResponse) error`.
    - Retry loop with exponential backoff.
    - HTTP POST with auth header.
  - Create `scopes/doc.ai/ai.constants.go`:
    - `DefaultBaseURL`, `DefaultModel`, `DefaultMaxRetries`, `DefaultBatchSize`,
      `DefaultTimeout`, `DefaultTemperature`, `DefaultTopP`.

- **Key mapping from pkg/ai/ai.go:**
  - `ai.Client` → `docai.Client` (same fields)
  - `ai.New(cfg)` → `docai.New(cfg)` (same constructor)
  - `ai.Summarize`, `ai.BatchSummarize`, etc. → same names on new struct
  - `ai.NewShaderPrompt` → `docai.NewShaderPrompt` (standalone function)
  - `ai.parseToonAnswer`, `ai.formatToonAnswer` → `docai.parseToonAnswer`, `docai.formatToonAnswer`
  - `ai.doRequest` → `docai.(*Client).doRequest` (on connector or client)

- **Verify:**
  - `go build ./scopes/doc.ai/...` succeeds.
  - Unit test coverage for `parseToonAnswer`, `formatToonAnswer`, `NewShaderPrompt`,
    `truncate`, and constructor defaults.
  - `go vet ./scopes/doc.ai/...` passes.

- **Blockers:** None.

- **Risk:** LOW. This is a direct 1:1 migration with no logic changes. The only
  risk is forgetting a field or method on the new Client — mitigated by comprehensive
  unit tests.

---

### `create-site-scope` — Create scopes/doc.site/ with site registry and LRU cache

- **What:**
  - Create `scopes/doc.site/site.go`:
    - `Registry` struct with `mu sync.RWMutex`, `sites map[string]*SiteEntry`,
      `dataDirs []string`, `cacheMax int`.
    - `SiteEntry` struct with `Config`, `Index`, `loaded`, `loadErr`.
    - `New(cfg coretypes.Config, extraDataDirs ...string) *Registry`.
    - Methods: `Init()`, `Close()`, `ListSites()`, `GetSite()`, `AddSite()`,
      `RemoveSite()`, `LoadIndex()`, `SaveIndex()`, `GetStats()`.
    - Private: `loadIndexFromDisk`, `evictLRU`, `clearSiteCache`, `saveSites`,
      `primaryDataDir`, `siteDataDir`.
    - `BuildTFIDF(chunks)`, `PrecomputeNorms(tfidf)`, `PrecomputeIDFCache(tfidf)`
      (delegate to `docindexer`, matching current `pkg/registry/registry.go` lines 462-472).
    - `Tokenize(text)` delegates to `docsearcher.Tokenize`.
    - `TruncateSummary(s, maxLen)` remains.
    - `lookupChunk(idx, chunkID)` helper.
    - `slugify(name)` helper.
  - Create `scopes/doc.site/site.connector.go`:
    - `slugify` function (moved from registry.go).
    - `saveSitesJSON(dataDir string, sites []coretypes.SiteConfig) error`.
    - `loadSitesJSON(dataDir string) (*coretypes.SiteConfigFile, error)`.
    - `loadIndexFromDiskFile(dataDir, siteID string) (*coretypes.SiteIndex, error)`.
    - `saveIndexToDisk(dataDir, siteID string, idx *coretypes.SiteIndex) error`.
    - All file I/O extracted from the manager. The manager calls connector methods.
  - Create `scopes/doc.site/site.constants.go`:
    - `DefaultCacheSize`, `DefaultConcurrency`, `DefaultRequestDelayMs`.

- **Key mapping from pkg/registry/registry.go:**
  - `registry.Registry` → `docsite.Registry`
  - `registry.New(cfg, extraDirs...)` → `docsite.New(cfg, extraDirs...)`
  - All public methods map 1:1
  - `registry.SearchAll()` → moves to merger (see `extract-registry-merger`)
  - `registry.BuildTFIDF`, `registry.PrecomputeNorms`, `registry.PrecomputeIDFCache`,
    `registry.Tokenize`, `registry.TruncateSummary` → `docsite.*` (thin wrappers)

- **Verify:**
  - `go build ./scopes/doc.site/...` succeeds.
  - Unit test: Create registry, AddSite, list, get, remove, re-init, verify persistence.
  - Unit test: LRU eviction works when cacheMax is exceeded.
  - `go vet ./scopes/doc.site/...` passes.

- **Blockers:** `fix-cross-dep` (keep codebase building cleanly).

- **Risk:** LOW-MEDIUM. The registry's `SearchAll` method uses goroutines and channels
  (lines 367-437 of registry.go). Moving this to a merger requires careful translation.
  Test `SearchAll` with at least 2 mock sites to verify concurrent search and merging.

---

### `extract-registry-merger` — Migrate registry search logic into mergers/

- **What:**
  - Create `mergers/search-registry.go`:
    - `SearchRegistry(query string, siteIDs []string, registry *docsite.Registry) ([]coretypes.SearchResult, int64)`.
    - This is the old `registry.SearchAll` algorithm (lines 367-437 of registry.go):
      goroutine-per-site, `LoadIndex`, `docsearcher.Search`, category filter merge,
      sort by score, limit, timing.
    - The lookupChunk helper stays in the merger (or in doc.site if used elsewhere).

- **Verify:**
  - `go build ./mergers/...` succeeds.
  - Unit test with mock registry containing 2 test indexes, verify results are merged,
    sorted by score, and limited correctly.

- **Blockers:** `create-site-scope` (needs Registry type).

- **Risk:** LOW. This is a mechanical move of one function.

---

### `split-mcp-handlers` — Split pkg/mcp/server.go into scopes/doc.mcp/

- **What:**
  - Create `scopes/doc.mcp/mcp.go`:
    - `Server` struct: `site *docsite.Registry`, `ai *docai.Client`,
      `logger *log.Logger`, `scanner *bufio.Scanner`, `shutdownCtx`,
      `requestTimeout`.
    - `New(site *docsite.Registry, ai *docai.Client, shutdownCtx) *Server`.
    - `Run()` — the main read loop.
    - `writeResponse`, `errorResponse`, `successResponse`, `toolSuccess`,
      `toolError`, `mustMarshalJSON`, `truncateContent`, `enforceCharLimit`, `isJSON`.
    - `handleRequest` — the dispatch switch on method name.
    - `handleInitialize` — initialize response.
  - Create `scopes/doc.mcp/tools.go`:
    - `handleToolsList` / `availableTools` — declare all 14 tools.
    - `handleToolsCall` — dispatch to individual tool handlers.
    - `dispatchTool` — switch on tool name, calls handler methods.
  - Create `scopes/doc.mcp/tool_search.go`:
    - `toolSearch` — parse args, call mergers.SearchRegistry or mergers.SearchSite/All.
    - `searchModeResults`, `searchModeSummary`, `searchModeAnswer`.
    - `formatResultItems`, `formatSearchResultsMarkdown`, `formatSources`, `currentQueryFromResults`.
  - Create `scopes/doc.mcp/tool_site.go`:
    - `toolAddSite`, `toolRemoveSite`, `toolCrawlSite`.
    - `crawlSite` — the background crawl goroutine that uses `flows.CrawlSite`.
  - Create `scopes/doc.mcp/tool_get.go`:
    - `toolGetPage`, `toolGetChunk`.
  - Create `scopes/doc.mcp/tool_list.go`:
    - `toolListSites`, `toolListPages`, `toolListCategories`.
    - `toolGetSite`.
  - Create `scopes/doc.mcp/tool_stats.go`:
    - `toolStats`.
  - Create `scopes/doc.mcp/tool_suggest.go`:
    - `toolSuggest`, `suggestTerms`, `suggestRelated`, `suggestConnections`.
  - Create `scopes/doc.mcp/tool_connect.go`:
    - `toolConnect`, `connectSideBySide`.
  - Create `scopes/doc.mcp/tool_ai_search.go`:
    - `toolAISearch`.
  - Create `scopes/doc.mcp/resources.go`:
    - `handleResourcesList`, `handleResourcesRead`, `readSiteResource`, `readDocResource`.
  - Create `scopes/doc.mcp/prompts.go`:
    - `handlePromptsList`, `handlePromptsGet`, `promptSearchDocs`, `promptSummarizeSite`.
  - Create `scopes/doc.mcp/mcp.constants.go`:
    - `DefaultRequestTimeout`, `MCPVersion`.

- **Key changes from pkg/mcp/server.go:**
  - Import `docmcp "github.com/neowspack/docxer/scopes/doc.mcp"` instead of
    `"github.com/neowspack/docxer/pkg/mcp"`.
  - Server struct fields: `reg *registry.Registry` → `site *docsite.Registry`.
  - All `s.reg.xxx` calls → `s.site.xxx`.
  - All `s.ai.xxx` calls → `s.ai.xxx` (same interface since docai mirrors pkg/ai).
  - Search calls: `s.reg.SearchAll(idList, query)` → `mergers.SearchRegistry(query, idList, s.site)`.
  - Crawl calls: the `crawlSite` method in server.go lines 1431-1523 manages an event bus
    and calls `flows.CrawlSite`. This stays structurally the same but uses `docsite.Registry`
    instead of `pkg/registry.Registry` to get site config.

- **Verify:**
  - `go build ./scopes/doc.mcp/...` succeeds.
  - Unit test: JSON-RPC dispatch for each tool with mock reg/ai succeeds.
  - `go vet ./scopes/doc.mcp/...` passes.

- **Blockers:** `create-ai-scope`, `create-site-scope`, `fix-cross-dep`.

- **Risk:** HIGH. This is the largest single change (2335 lines → ~15 files).
  Mitigation: process 1 method group at a time, keep `pkg/mcp/server.go` building until
  all new files exist, swap the import in `cmd/mcp/main.go` last.

---

### `create-strapper` — Create strapper/ package

- **What:**
  - Create `strapper/strapper.go`:
    - `type App struct { Site *docsite.Registry; AI *docai.Client; /* ... */ }`.
    - `func Bootstrap(ctx context.Context) (*App, error)`:
      - Load config via `config.LoadMerged()`.
      - Determine data dirs: primary from config, extra from LocalDataDir(), GlobalDataDir().
      - Initialize `docsite.Registry` with all data dirs.
      - Conditionally create `docai.Client` if AI config is non-empty.
      - Return `*App` with all wired dependencies.
    - `func (a *App) Close() error` — clean up registry, close AI client.

- **Verify:**
  - `go build ./strapper/...` succeeds.
  - `go vet ./strapper/...` passes.

- **Blockers:** `create-ai-scope`, `create-site-scope`.

- **Risk:** LOW. This is pure assembly — no logic to get wrong.

---

### `update-cmd-mcp` — Rewrite cmd/mcp/main.go for strapper

- **What:**
  - Replace:
    ```go
    import (
      "github.com/neowspack/docxer/pkg/ai"
      "github.com/neowspack/docxer/pkg/mcp"
      "github.com/neowspack/docxer/pkg/registry"
    )
    ```
    with:
    ```go
    import (
      "github.com/neowspack/docxer/scopes/doc.ai"
      "github.com/neowspack/docxer/scopes/doc.mcp"
      "github.com/neowspack/docxer/scopes/doc.site"
      "github.com/neowspack/docxer/strapper"
    )
    ```
  - Replace `registry.New(...)` + `reg.Init()` + `ai.New(...)` with `strapper.Bootstrap(ctx)`.
  - Replace `mcp.New(reg, aiClient, ctx)` with `docmcp.New(app.Site, app.AI, ctx)`.
  - Keep the banner `init()` and config load.

- **Verify:**
  - `go build ./cmd/mcp/...` succeeds.
  - `bin/mcp` starts, accepts stdin JSON-RPC, responds to `initialize`.

- **Blockers:** `split-mcp-handlers`, `create-strapper`.

- **Risk:** LOW. The main function was already doing this manually; strapper just
  extracts the wiring to a shared location.

---

### `update-cmd-ctl` — Rewrite cmd/ctl/main.go for strapper

- **What:**
  - Remove `import "github.com/neowspack/docxer/pkg/ai"` and `import pkgtypes "github.com/neowspack/docxer/pkg/types"`.
  - Replace `ai.New(pkgtypes.AIConfig{...})` and `aiClient.BatchSummarize(...)`
    (lines 382-408) with `docai.New(types.AIConfig{...})` and `docaiClient.BatchSummarize(...)`.
  - All uses of `pkgtypes.Chunk` → `coretypes.Chunk`.
  - Use `docsite.Registry` if needed (currently ctl doesn't use registry, just
    `docstorage.Store` and `mergers`).

- **Verify:**
  - `go build ./cmd/ctl/...` succeeds.
  - `bin/ctl stats`, `bin/ctl sites list`, `bin/ctl search "test"` all work.

- **Blockers:** `create-ai-scope`.

- **Risk:** LOW. Only the AI enrichment path in `handleIndex` (lines 380-408) uses
  `pkg/ai` and `pkg/types`. Everything else uses `mergers` and `docstorage` already.

---

### `update-cmd-index-docs` — Rewrite cmd/index-docs/main.go

- **What:**
  - Remove `import "github.com/neowspack/docxer/pkg/registry"`.
  - Replace `registry.BuildTFIDF(chunks)` with `docindexer.BuildTFIDF(chunks)`.
  - Replace `registry.PrecomputeNorms(tfidf)` with `docindexer.PrecomputeNorms(tfidf)`.
  - Replace `registry.PrecomputeIDFCache(tfidf)` with `docindexer.PrecomputeIDFCache(tfidf)`.

- **Verify:**
  - `go build ./cmd/index-docs/...` succeeds.
  - `bin/index-docs` produces the same output as before (compare index.json).

- **Blockers:** None (docindexer already exports all 3 functions).

- **Risk:** LOW. The three functions are already defined in `scopes/doc.indexer`.
  The old registry was just a passthrough.

---

### `migrate-tests` — Migrate pkg/* tests to scopes/ equivalents

- **What:**
  - `tests/suites/unit/pkg_ai_prompts_test.go` → update imports to `docai`,
    keep test logic identical.
  - `tests/suites/unit/pkg_ai_request_test.go` → same.
  - `tests/suites/unit/pkg_registry_test.go` → update imports to `docsite`,
    keep test logic identical.
  - `tests/suites/unit/pkg_mcp_tools_test.go` → update imports to `docmcp`,
    `docsite`, `docai`.
  - `tests/runner/config.go` → update package paths for migrated test suites.
  - `tests/suites/integration/integration_registry_test.go` → update imports to `docsite`.
  - Check `tests/suites/unit/pkg_crawler_*`, `pkg_extract_*`, `pkg_store_*`:
    if the old pkg still exists, these tests should still pass until the pkg is deleted.
    Once the pkg is deleted, the tests must be updated or removed if the scope has
    equivalent coverage.

- **Verify:**
  - `go test -tags=unit ./tests/suites/unit/...` passes.
  - `go test -tags=integration ./tests/suites/integration/...` passes.

- **Blockers:** All scope creation todos above.

- **Risk:** LOW-MEDIUM. Some test files may have subtle expectations about package
  internals. Run the tests after each scope migration, not just at the end.

---

### `delete-old-pkgs` — Delete old pkg/ packages

- **What:**
  - Remove directories:
    - `pkg/ai/` (rm -rf)
    - `pkg/registry/` (rm -rf)
    - `pkg/mcp/` (rm -rf)
    - `pkg/crawler/` (rm -rf)
    - `pkg/extract/` (rm -rf)
    - `pkg/store/` (rm -rf)
    - `pkg/types/` (rm -rf)
  - Remove `pkg/` entirely if empty after.

- **Verify:**
  - `go build ./...` succeeds (no broken imports).
  - `go vet ./...` passes.

- **Blockers:** All update-cmd-* todos above, migrate-tests.

- **Risk:** HIGH if done too early. The build will break if any consumer still imports
  a deleted package. MUST be done last, after every import of `pkg/` has been replaced.

---

## 5. CRITICAL PATHS & DEPENDENCIES

### Dependency graph (arrows mean "depends on")

```
fix-cross-dep
    │
    ▼
create-ai-scope ──────────────────────────┐
    │                                      │
    ▼                                      ▼
create-site-scope ──── extract-registry-merger
    │                                      │
    ▼                                      │
split-mcp-handlers ◄───────────────────────┘
    │
    ▼
create-strapper
    │
    ├────► update-cmd-mcp
    ├────► update-cmd-ctl
    └────► update-cmd-index-docs
               │
               ▼
          migrate-tests
               │
               ▼
          delete-old-pkgs
               │
               ▼
          verify-build
```

### Spine (must be serial, everything else blocks on this):
1. `fix-cross-dep` → `create-ai-scope` + `create-site-scope` → `split-mcp-handlers` → `create-strapper` → `update-cmd-mcp` → `migrate-tests` → `delete-old-pkgs` → `verify-build`

### Parallelizable:
- `create-ai-scope` and `create-site-scope` can be done in parallel
- `extract-registry-merger` can be done in parallel with `split-mcp-handlers` (since it depends on `create-site-scope` but the merger is independent of the MCP handlers)
- `update-cmd-ctl` and `update-cmd-index-docs` can be done in parallel
- `migrate-tests` can begin as soon as individual scopes are created (doesn't need all of them)

---

## 6. TESTING STRATEGY

| Layer | What to test | How | Command |
|-------|-------------|-----|---------|
| Unit: docai | Constructor, TOON parsing, prompt building, truncation | Go table tests | `go test -tags=unit -run TestAI ./tests/suites/unit/` |
| Unit: docsite | CRUD, LRU cache, slugify, stats | Go table tests with temp dirs | `go test -tags=unit -run TestSite ./tests/suites/unit/` |
| Unit: docmcp | JSON-RPC dispatch for each tool, error responses | Mock site + ai interfaces | `go test -tags=unit -run TestMCP ./tests/suites/unit/` |
| Unit: mergers | SearchRegistry concurrency, sorting, limiting | Mock 2-3 site indexes | `go test -tags=unit -run TestMergers ./tests/suites/unit/` |
| Integration: docsite | Real file I/O: AddSite, SaveIndex, LoadIndex, crash recovery | Temp dir with sites.json | `go test -tags=integration ./tests/suites/integration/` |
| Smoke | All 5 binaries build and print usage | `go build` and `--help` | `make test-smoke` |
| Reality | Full crawl-index-search cycle with real HTTP | Requires network | `make test-reality` |

### Minimum coverage bar for "done":
- Every new scope has at least 1 unit test file.
- `make test-all` passes with 0 failures.
- `go vet ./...` produces 0 warnings.

---

## 7. KNOWN RISKS & OPEN QUESTIONS

| Risk | Impact | Mitigation |
|------|--------|------------|
| `docai.Client` constructor signature differs subtly from `ai.Client` | HIGH — breaks all callers | Keep the exact same signature `New(cfg coretypes.AIConfig) *Client`. Add a compile-time interface check. |
| `docsite.Registry` search concurrency (goroutine leak if site doesn't exist) | MEDIUM — hanging test | Use context cancellation. Add timeout to SearchRegistry. |
| MCP `crawlSite` background goroutine (server.go ~1431-1523) references `s.reg` extensively | HIGH — subtle behavior change | Write characterization test first. The events, progress bars, and error handling must match exactly. |
| `scopes/doc.mcp` imports multiple scopes (`docsite`, `docai`) and mergers | LOW — allowed by SMO (scopes import core, mergers import scopes) | Ensure doc.mcp imports only through mergers, not directly from other scopes. |
| `pkg/extract` still used by `scopes/doc.storage` AND `pkg/store` | HIGH — can't delete pkg/extract until both are fixed | Fix `scopes/doc.storage` first (todo `fix-cross-dep`), then delete `pkg/store` entirely (already superseded by doc.storage). |
| `cmd/index-docs/main.go` has its own Markdown parsing that duplicates doc.discovery | LOW — out of scope | Leave it as-is. It's a standalone index builder, not part of the running system. |

### Open questions (decide at execution time):

1. Does `scopes/doc.mcp` need its own package or should it remain as separated files under
   `scopes/doc.mcp/`? **Decision: package `docmcp` with files split by concern.**

2. Should the old `pkg/crawler/` be deleted even though nothing imports it? It's dead code.
   **Decision: Delete it.**

3. Should `pkg/store/` be deleted even though `scopes/doc.storage/` covers the same API?
   **Decision: Delete it. No remaining imports.** Verify nothing imports it first.

4. Should `slugify` be duplicated in `docsite` or extracted to `core/`? **Decision: Keep in
   `docsite/site.connector.go`. It's a simple helper, not worth its own file in core/.**

---

## 8. VERIFICATION CHECKLIST

Before closing this plan, the executor must check:

- [ ] `go build ./...` succeeds
- [ ] `go vet ./...` passes with 0 warnings
- [ ] `make test-unit` passes
- [ ] `make test-integration` passes
- [ ] `make test-smoke` passes (all 5 binaries build)
- [ ] `bin/mcp` accepts stdin JSON-RPC and responds to `initialize`
- [ ] `bin/ctl sites list` shows registered sites
- [ ] `bin/ctl search "test"` returns results
- [ ] `bin/serve` starts and serves `/healthz`
- [ ] No remaining imports of `github.com/neowspack/docxer/pkg/` anywhere in the codebase
- [ ] `pkg/` directory is deleted

