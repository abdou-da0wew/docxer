# Deployment

## Production Setup

Docxer runs as a background MCP server process. For production, use systemd (Linux) or launchd (macOS) to manage the service.

### Directory Layout (Production)

```
/opt/docxer/
├── bin/
│   ├── docxer-mcp
│   ├── docxer-tester
│   ├── docxer-serve
│   └── docxer-index
├── data/
│   ├── sites.json
│   └── <site-id>/
│       ├── index.json
│       └── pages/
├── config/
│   └── config.json
└── logs/
```

### Systemd Service

A systemd unit file is provided at `scripts/indexer.service`:

```ini
[Unit]
Description=Docxer MCP Documentation Server
After=network.target

[Service]
Type=simple
User=docxer
Group=docxer
WorkingDirectory=/opt/docxer
ExecStart=/opt/docxer/bin/docxer-mcp serve
Restart=always
RestartSec=10
Environment=DOCXER_DATA_DIR=/opt/docxer/data
Environment=DOCXER_LOG_LEVEL=info
Environment=DOCXER_LOG_FORMAT=json
StandardOutput=append:/opt/docxer/logs/access.log
StandardError=append:/opt/docxer/logs/error.log

[Install]
WantedBy=multi-user.target
```

Install it:

```bash
sudo useradd -r -s /bin/false docxer
sudo mkdir -p /opt/docxer/{bin,data,config,logs}
sudo cp build/docxer-* /opt/docxer/bin/
sudo cp scripts/indexer.service /etc/systemd/system/docxer.service
sudo systemctl daemon-reload
sudo systemctl enable docxer
sudo systemctl start docxer
```

### Control Script

A control script is at `scripts/ctl.sh`:

```bash
# Start all services
./scripts/ctl.sh start

# Stop all services
./scripts/ctl.sh stop

# Restart
./scripts/ctl.sh restart

# Check status
./scripts/ctl.sh status

# View logs
./scripts/ctl.sh logs

# Health check
./scripts/ctl.sh health
```

## Configuration

Create production config at `/opt/docxer/config/config.json`:

```json
{
  "data_dir": "/opt/docxer/data",
  "storage": "sqlite",
  "log": {
    "level": "info",
    "format": "json"
  },
  "crawler": {
    "max_concurrency": 8,
    "rate_limit": 20,
    "request_timeout": 30,
    "max_pages": 10000,
    "user_agent_rotation": true
  },
  "ai": {
    "api_key": "${DOCXER_AI_API_KEY}",
    "model": "gpt-4o-mini",
    "base_url": "https://api.openai.com/v1",
    "temperature": 0.3,
    "max_tokens": 2048
  }
}
```

Use `DOCXER_AI_API_KEY` env var for the API key (never hardcode in config files).

## Docker

Build a Docker image using the provided install script:

```dockerfile
FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY . .
RUN go build -o /build/docxer-mcp ./cmd/mcp && \
    go build -o /build/docxer-serve ./cmd/serve && \
    go build -o /build/docxer-index ./cmd/index

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /build/* /usr/local/bin/
EXPOSE 8080
VOLUME ["/data"]
ENV DOCXER_DATA_DIR=/data
CMD ["docxer-mcp", "serve"]
```

Build and run:

```bash
docker build -t docxer .
docker run -d \
  --name docxer \
  -p 8080:8080 \
  -v docxer-data:/data \
  -e DOCXER_AI_API_KEY=sk-... \
  docxer
```

## HTTP Dashboard

The optional HTTP dashboard (`docxer-serve`) provides a web UI for monitoring:

```bash
docxer-serve --addr :8080 --data-dir /opt/docxer/data
```

Endpoints:
- `/` -- Dashboard overview
- `/sites` -- Site list with status
- `/search` -- Search playground
- `/health` -- Health check (returns `{ "status": "ok" }`)
- `/health/detailed` -- Detailed health (internal/admin only)

For production, run `docxer-serve` behind a reverse proxy (nginx, Caddy).

## Periodic Re-indexing

Schedule regular re-indexing via cron:

```bash
# Nightly re-index all sites
0 3 * * * /opt/docxer/bin/docxer-mcp --config /opt/docxer/config/config.json index --all >> /opt/docxer/logs/reindex.log 2>&1
```

## Backups

Back up the data directory:

```bash
tar czf /backups/docxer-$(date +%Y%m%d).tar.gz /opt/docxer/data
```

For SQLite, use `.backup`:

```bash
sqlite3 /opt/docxer/data/docxer.db ".backup '/backups/docxer-$(date +%Y%m%d).db'"
```

## Monitoring

- Logs: structured JSON at `/opt/docxer/logs/`
- Health endpoint: `/health` on the HTTP dashboard
- Systemd: `systemctl status docxer`
- Resource limits: configure via systemd `MemoryMax` and `CPUQuota`

## Scaling Considerations

- **Storage**: SQLite handles millions of chunks. For very large sites (>100K pages), consider splitting into multiple Docxer instances with separate `data_dir` paths.
- **Concurrency**: Adjust `crawler.max_concurrency` based on available network bandwidth and target server rate limits.
- **Memory**: TF-IDF indexes are per-site and loaded on demand. Each site with ~10K chunks uses roughly 50-100MB of RAM.
