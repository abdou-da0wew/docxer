# Docxer

Docxer is an MCP (Model Context Protocol) server that indexes, searches, and retrieves documentation sites. It crawls technical documentation, builds a local search index using TF-IDF with cosine similarity, and exposes 14 MCP tools for LLM-powered documentation workflows.

## What It Does

- **Crawl**: Discover and fetch pages from documentation sites using 6 discovery methods (sitemap, HTML, ReadTheDocs, Docusaurus, GitBook, MkDocs).
- **Extract**: Parse HTML content, split into heading-aligned chunks, strip navigation/boilerplate.
- **Index**: Build a TF-IDF vector index with BM25-style scoring per site, with precomputed norms for fast queries.
- **Search**: Query across indexed sites with ranked results, AI-synthesized answers, or cross-topic connections.
- **Serve**: Expose all capabilities as MCP tools over stdio JSON-RPC 2.0.

## Architecture

Docxer follows SMO (Scoped Modular Orchestration) architecture:

```
cmd/              -- Entry points (mcp, tester, serve, index)
scopes/           -- Self-contained business capabilities
  doc.crawler/      -- HTTP fetching, rate limiting, robots.txt
  doc.discovery/    -- Site structure discovery (6 plugins)
  doc.extractor/    -- HTML parsing, content extraction, chunking
  doc.indexer/      -- TF-IDF indexing, norm precomputation
  doc.searcher/     -- Cosine similarity search, AI synthesis
  doc.storage/      -- Persistence (JSON flat files, SQLite)
mergers/          -- Cross-scope coordination (stateless)
flows/            -- Business orchestration
strappers/        -- Boot-time initialization only
pkg/              -- Shared packages (MCP server, config, types)
```

## Key Concepts

- **Site**: A registered documentation source with a discovery method, URL filter, and crawl schedule.
- **Page**: A single documentation page within a site, split into chunks.
- **Chunk**: A heading-aligned section of a page, the atomic searchable unit.
- **Index**: Per-site TF-IDF vector space model with precomputed document norms.
- **Search Mode**: One of `results`, `summary`, `answer`, `connections`, `understand`.

## Quick Links

- [Quickstart](quickstart.md) -- Install and run in 5 minutes.
- [Usage](usage.md) -- CLI commands and MCP tool examples.
- [Configuration](configuration.md) -- Dual config system reference.
- [Architecture](architecture.md) -- SMO structure, data flow, component relationships.
- [API Reference](api.md) -- All 14 MCP tools with JSON schemas.
- [Tester TUI](tester.md) -- Interactive test runner interface.
- [Development](development.md) -- Building, testing, contributing.
- [Deployment](deployment.md) -- Systemd, Docker, production setup.
- [Dual Config System](dual-config.md) -- Config resolution and precedence.

## License

MIT
