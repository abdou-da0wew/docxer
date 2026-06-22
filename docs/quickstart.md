# Quickstart

Install Docxer and index your first documentation site in 5 minutes.

## Prerequisites

- Go 1.21+ (module requires go 1.26.4 but 1.21+ works for source builds)
- Linux, macOS, or Windows

## Install

### From source

```bash
git clone https://github.com/your-org/docxer.git
cd docxer
make build
```

This produces `build/docxer-mcp`, `build/docxer-tester`, `build/docxer-serve`, and `build/docxer-index` binaries.

### Using install script

```bash
curl -fsSL https://raw.githubusercontent.com/your-org/docxer/main/install/install.sh | bash
```

### Windows (PowerShell)

```powershell
iwr -Uri https://raw.githubusercontent.com/your-org/docxer/main/install/install.ps1 | iex
```

## First Run

### 1. Add a documentation site

```bash
./build/docxer-mcp \
  --config ~/.doc/config.json \
  add "Go Standard Library" \
  --sitemap https://golang.org/sitemap.xml \
  --filter "^/pkg/"
```

This registers the Go stdlib docs with a sitemap discovery method, filtering only package pages.

### 2. Crawl and index

```bash
./build/docxer-mcp --config ~/.doc/config.json crawl "Go Standard Library"
```

The crawler fetches discovered pages, extracts content, splits into chunks, and builds a TF-IDF index. Progress is reported via structured logs.

### 3. Search

```bash
# Raw search
./build/docxer-mcp --config ~/.doc/config.json search "http.Handler"

# AI-synthesized answer
./build/docxer-mcp --config ~/.doc/config.json answer "How does HandleFunc work?"
```

### 4. Connect MCP server to your AI client

Run the MCP server in stdio mode:

```bash
./build/docxer-mcp --config ~/.doc/config.json serve
```

Configure your AI client (Claude, Cursor, etc.) to launch this command as an MCP subprocess. The client can then call the 14 `docs_*` tools directly.

## Configuration

Docxer uses a dual config system:

1. **Global**: `~/.doc/config.json` -- applies to all projects
2. **Local**: `.doc/config.json` -- per-project overrides

Create a minimal config:

```json
{
  "data_dir": "/home/user/docxer-data",
  "storage": "json",
  "mcp": {
    "host": "localhost",
    "port": 8080
  }
}
```

See [Configuration](configuration.md) for the full reference.

## What's Next

- [Usage](usage.md) -- Detailed command and tool examples
- [Architecture](architecture.md) -- How Docxer is structured
- [API Reference](api.md) -- Full MCP tool documentation
- [Tester TUI](tester.md) -- Interactive test runner
