# Development

## Prerequisites

- Go 1.21+ (module uses 1.26.4 in go.mod but 1.21+ is sufficient)
- Make

## Building

```bash
# All binaries
make build

# Individual binaries
go build -o build/docxer-mcp ./cmd/mcp
go build -o build/docxer-tester ./cmd/tester
go build -o build/docxer-serve ./cmd/serve
go build -o build/docxer-index ./cmd/index

# Cross-compile
GOOS=linux GOARCH=amd64 make build
GOOS=darwin GOARCH=arm64 make build
GOOS=windows GOARCH=amd64 make build
```

Output binaries go to `build/`.

## Testing

Docxer has a 4-tier test suite. Tests are selected via Go build tags:

```bash
# Unit tests (no build tag, run by default)
go test ./...

# Integration tests (require network access)
go test -tags=integration ./...

# Smoke tests (end-to-end against real sites)
go test -tags=smoke ./...

# Reality tests (full production simulation)
go test -tags=reality ./...
```

### Interactive Test Runner

```bash
# Build and run
make tester
# or
go run ./cmd/tester
```

This launches a bubbletea TUI that lists all test files from `tests/runner/config.go` with their build tag categories. Navigate with arrow keys, press Enter to run a test, or tag-filter with `/`.

Test file registry is in `tests/runner/config.go`:

```go
var TestFiles = []TestFile{
    {Name: "storage_json_test.go", Tags: "unit"},
    {Name: "storage_sqlite_test.go", Tags: "unit"},
    {Name: "crawler_test.go", Tags: "integration"},
    {Name: "search_smoke_test.go", Tags: "smoke"},
    {Name: "full_e2e_test.go", Tags: "reality"},
}
```

### Makefile Targets

| Target | Description |
|--------|-------------|
| `make build` | Build all binaries |
| `make test` | Run unit tests |
| `make test-all` | Run all test tiers |
| `make test-integration` | Integration tests only |
| `make test-smoke` | Smoke tests only |
| `make test-reality` | Reality tests only |
| `make tester` | Build tester binary |
| `make clean` | Remove build artifacts |
| `make lint` | Run golangci-lint |

## Project Structure

```
core/
  config/     -- Configuration loading and types
  types/      -- Domain type definitions (SiteConfig, Page, Chunk, etc.)
scopes/       -- Isolated capabilities, each with own package alias
  doc.crawler/   doccrawler     -- HTTP fetching, rate limiting, robots.txt
  doc.discovery/ docdiscovery   -- Site structure discovery plugins
  doc.extractor/ docextractor   -- HTML parsing, content extraction, chunking
  doc.indexer/   docindexer     -- TF-IDF indexing, norm precomputation
  doc.searcher/  docsearcher    -- Search scoring, AI synthesis
  doc.storage/   docstorage     -- Persistence backends
mergers/                      -- Cross-scope coordination
  crawl-discover.go            -- Discovery + Crawl
  index-page.go                -- Extract + Index
  search-query.go              -- Search + AI
flows/                        -- Business orchestration
  crawl-site.go                -- Full crawl event
  reindex-site.go              -- Re-index orchestration
  full-workflow.go             -- Crawl + index
pkg/
  mcp/                        -- MCP server (14 tool registrations)
strappers/
  bootstrap.go                -- Boot init (placeholder in this rev)
```

## Adding a New Scope

1. Create `scopes/doc.<capability>/` directory
2. Write the scope's manager with exported functions
3. Register types in `core/types/types.go` if needed
4. Create a merger in `mergers/` that wires this scope to others
5. If it's a full workflow, create a flow in `flows/`

Rules:
- Scope must NOT import from another scope directory
- Merger must be a stateless function, never a class
- Flow must be a function, never a class
- All I/O goes through the scope, not through mergers or flows

## Adding a New MCP Tool

1. Define the JSON-RPC method name and input/output schemas in `pkg/mcp/server.go`
2. Register the tool in the `ToolRegistry`
3. Implement the handler function

```go
// Pattern for adding a tool
registry.Register("docs_my_tool", handlers.MyToolHandler)
```

The handler receives `json.RawMessage` parameters and returns `(interface{}, error)`.

## Adding a New Discovery Plugin

1. Implement the `Discoverer` interface in `scopes/doc.discovery/`
2. Register the plugin in `discovery.go`

```go
type Discoverer interface {
    Discover(ctx context.Context, cfg coretypes.SiteConfig) ([]string, error)
}
```

## Code Style

- No comments in production code unless explaining a non-obvious decision
- Errors use codes not raw messages (see `core/types/` for error codes)
- All log entries are structured (operation name, trace ID, timing, outcome)
- Tests use `gotest` conventions with `t.Run()` subtables

## AGENTS.md

If you use an AI coding agent with this project, instruct it to read the `AGENTS.md` file in the project root for project-specific conventions and constraints.
