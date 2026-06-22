# Tester TUI

Docxer includes an interactive terminal UI for running tests across all 4 tiers. It uses [bubbletea](https://github.com/charmbracelet/bubbletea) for the TUI and lists tests from `tests/runner/config.go`.

## Launch

```bash
# From source
go run ./cmd/tester

# From build
./build/docxer-tester

# Build target
make tester
```

## Interface

The TUI presents a list of test files organized by tier. Each test file shows:

- **Name**: The test file path (relative to `tests/`)
- **Tags**: Build tag category (`unit`, `integration`, `smoke`, `reality`)
- **Status**: idle, running, passed (green), failed (red), skipped (gray)

### Navigation

| Key | Action |
|-----|--------|
| `↑` / `↓` | Move selection |
| `Enter` | Run selected test |
| `a` | Run all tests |
| `r` | Run all tests in current tier |
| `s` | Skip selected test |
| `/` | Filter by tag or name |
| `Esc` | Clear filter / go back |
| `q` / `Ctrl+C` | Quit |

## Test Tiers

### Unit (`//go:build unit`)

Fast, no external dependencies. Test individual scopes in isolation:

- `storage_json_test.go` -- JSON backend CRUD
- `storage_sqlite_test.go` -- SQLite backend with FTS5
- `extractor_test.go` -- HTML parsing and chunking
- `indexer_test.go` -- TF-IDF build and query
- `config_test.go` -- Config loading and merging

### Integration (`//go:build integration`)

Require network access. Test cross-scope coordination through mergers:

- `crawler_test.go` -- HTTP fetching with rate limiting
- `discovery_test.go` -- Sitemap and HTML discovery against real URLs
- `merger_crawl_test.go` -- Crawl-discover merger pipeline
- `merger_search_test.go` -- Search-query merger with AI synthesis

### Smoke (`//go:build smoke`)

End-to-end against one real documentation site. Fast enough to run before commits:

- `search_smoke_test.go` -- Index a small site, run searches, verify results
- `mcp_smoke_test.go` -- Start MCP server, call all 14 tools, verify responses
- `flow_smoke_test.go` -- Run crawl-site flow end to end

### Reality (`//go:build reality`)

Full production simulation. Index multiple real sites, run concurrent searches, verify search quality:

- `full_e2e_test.go` -- Register 3 real sites, crawl, index, run 20 queries
- `performance_test.go` -- Measure crawl speed, index time, search latency
- `quality_test.go` -- Compare search results against expected outputs

## Test Configuration

The test file registry is in `tests/runner/config.go`:

```go
type TestFile struct {
    Name     string
    Tags     string
    Path     string
    Timeout  time.Duration
}

var TestFiles = []TestFile{
    {Name: "storage_json_test", Tags: "unit", Path: "tests/storage_json_test.go", Timeout: 5 * time.Second},
    {Name: "storage_sqlite_test", Tags: "unit", Path: "tests/storage_sqlite_test.go", Timeout: 10 * time.Second},
    {Name: "crawler_test", Tags: "integration", Path: "tests/crawler_test.go", Timeout: 60 * time.Second},
    {Name: "search_smoke_test", Tags: "smoke", Path: "tests/search_smoke_test.go", Timeout: 120 * time.Second},
    {Name: "full_e2e_test", Tags: "reality", Path: "tests/full_e2e_test.go", Timeout: 300 * time.Second},
}
```

## Adding Tests to the TUI

1. Write the test file in `tests/` with the appropriate build tag
2. Register it in `tests/runner/config.go`
3. Rebuild the tester binary

The TUI will automatically pick up the new test file and display it in the correct tier.

## Test Output

When a test runs, the TUI captures stdout/stderr and displays it in a scrollable panel below the test list. Key bindings during test output:

| Key | Action |
|-----|--------|
| `↑` / `↓` | Scroll output |
| `PgUp` / `PgDn` | Page scroll |
| `Esc` | Close output panel |
| `r` | Re-run test |

## CI Integration

The tester can also run non-interactively for CI:

```bash
# Run all unit tests
go test -tags=unit ./tests/...

# Run all tiers
go test -tags=unit,integration,smoke ./tests/...
```

The CI pipeline in GitHub Actions can use the `Makefile` targets:

```yaml
- name: Unit tests
  run: make test

- name: Integration tests
  run: make test-integration

- name: Smoke tests
  run: make test-smoke
```
