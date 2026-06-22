# Known Issues

## Fixed Issues
- Concurrency=Port bug: registry.go:140 used `r.cfg.Serve.Port` (8080) instead of 4 — fixed in Phase 0
- sites.json corruption: all `"concurrency": 8080` reset to `"concurrency": 4` — fixed in Phase 0
- Missing Content-Type filter: FetchPage downloaded non-HTML content — fixed in Phase 0

## Failed Attempts
(None yet)

## Open Issues
- LRU eviction is broken: evictLRU only removes the first loaded entry
- No SQLite/FTS5 backend (Phase 3)
- No robots.txt support (Phase 4)
- No real-time dashboard progress (Phase 8)
