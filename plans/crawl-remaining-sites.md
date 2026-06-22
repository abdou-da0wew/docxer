---
name: crawl-remaining-sites
description: "Crawl and index the two remaining unindexed sites (fabric-docs, docxer-docs) using existing CLI and MCP tooling, deduplicate fabric-docs vs fabric-site, and verify all 6 sites in the registry have valid indexes."
todos:
  audit-registry: "Audit sites.json registry: identify all unindexed and stale sites, verify fabric-docs vs fabric-site duplication"
  deduplicate-fabric-sites: "Remove the stale fabric-docs entry from sites.json and its pages directory; keep fabric-site as canonical"
  re-crawl-fabric-site: "Re-crawl fabric-site from sitemap to discover any pages missed in the initial crawl (currently 56 vs 100 raw pages)"
  re-index-fabric-site: "Build a fresh TF-IDF index from the re-crawled fabric-site pages"
  live-crawl-docxer-docs: "Crawl the docxer.dev/docs website (currently only has static index from docs/*.md)"
  index-and-verify-all: "Index docxer-docs live data, run stats on all 6 sites, confirm every site has pages > 0 and a valid index.json"
mindset: >
  This is a data-cleanup operation, not a feature build. The existing crawl and index
  pipelines are production-tested (fabric-site, minecraft-wiki, shaderlabs, sodium all
  ran successfully). The risk is not the tooling — it's duplicate state and stale data.
  Approach this like a DBA: audit first, clean duplicates before adding new data, and
  verify every site after the operation. If any external site (fabric, docxer.dev) is
  unreachable, the plan degrades gracefully: statically re-index what we already have
  and flag the failed crawl for manual inspection. Do not rebuild, re-architect, or
  refactor any tooling during this task — use `bin/ctl` commands exclusively.
---
---

### 1. CONTEXT & OBJECTIVE

**Current state (from `data/sites.json`):**

| Site ID | Pages | Chunks | Status |
|---------|-------|--------|--------|
| docxer-docs | 10 | 43 | Static index only (from `docs/*.md`) |
| fabric-docs | 0 | 0 | Pages dir has 100 raw .json files, but NO index.json |
| fabric-site | 56 | 473 | Fully indexed, same source as fabric-docs |
| minecraft-wiki-shader | 331 | 13279 | Fully indexed |
| shaderlabs-wiki | 31 | 271 | Fully indexed |
| sodium-wiki | 23 | 265 | Fully indexed |

**Problems to fix:**
- `fabric-docs` and `fabric-site` both point at the same sitemap (`https://docs.fabricmc.net/sitemap.xml`). `fabric-docs` was never indexed; `fabric-site` was. The 100 raw pages in `data/fabric-docs/pages/` are orphaned.
- `docxer-docs` has a static TF-IDF index built from local Markdown files. If `docxer.dev` serves live HTML docs, a live crawl would produce richer content (headings, categories, real HTML structure).

**Success condition:** `bin/ctl stats` shows all 5 sites (after removing fabric-docs) with pages > 0 and valid last_indexed_at timestamps. docxer-docs has a live-crawled index if the site is reachable, or a fresh static index if not.

**Out of scope:**
- No changes to the MCP server, CLI tool, crawler, or indexer Go code
- No adding new sites beyond the existing registry entries
- No schema migrations or data format changes
- No AI re-enrichment of already-indexed chunks

### 2. ARCHITECTURE DECISION

**Approach: CLI-first, MCP-as-backup**

Use `bin/ctl` for all operations — it has `crawl`, `index`, `sites list`, `sites remove`, and `stats` commands. The MCP `docs_crawl_site` tool does the same thing but runs asynchronously (goroutine) and logs to stderr, making it harder to verify completion in a scripted flow. The CLI is synchronous with progress bars and exit codes — better for a task list.

**Fallback plan if live crawl fails:**
- If `docs.fabricmc.net` is unreachable during re-crawl, regenerate the index from the existing pages in `data/fabric-site/pages/` using `bin/ctl index fabric-site`
- If `docxer.dev` is unreachable, keep the existing static index from `docs/*.md` (already at `.doc/data/docxer-docs/index.json`)

### 3. FILE/DIRECTORY STRUCTURE

No new files. The following paths are touched:

```
data/
├── sites.json              # Updated: fabric-docs removed, fabric-site page_count updated
├── fabric-site/
│   ├── pages/              # Re-crawled: more or updated .json files
│   └── index.json          # Rebuilt after re-crawl
├── docxer-docs/
│   ├── pages/              # NEW — created by live crawl from docxer.dev
│   └── index.json          # NEW — created by index after live crawl
data/fabric-docs/           # Removed entirely (deduplicated)
.doc/data/sites.json        # Updated if docxer-docs index changes
```

### 4. DETAILED TODO BREAKDOWN

**audit-registry — Audit sites.json registry**
- **What:** Read `data/sites.json`. Run `bin/ctl sites list` and `bin/ctl stats`. Confirm the discrepancy between fabric-docs (0 pages) vs fabric-site (56 pages) sharing the same sitemap. Check that all 4 indexed sites have valid `index.json` files.
- **Verify:** `bin/ctl stats` output matches the sites.json analysis above.
- **Risk:** None — read-only operation.

**deduplicate-fabric-sites — Remove stale fabric-docs entry**
- **What:** Run `bin/ctl sites remove fabric-docs` to remove the duplicate registry entry. Then delete `data/fabric-docs/` directory (100 orphaned page files). Keep `fabric-site` as the canonical entry.
- **Verify:** `bin/ctl sites list` shows no `fabric-docs` entry. `ls data/fabric-docs` returns "No such file or directory."
- **Blockers:** audit-registry must complete first.
- **Risk:** LOW. If we later decide fabric-docs had better data, we'd need to re-crawl. But fabric-site already has the indexed index so it's the canonical source.

**re-crawl-fabric-site — Re-crawl fabric-site from sitemap**
- **What:** Run `bin/ctl crawl fabric-site`. The sitemap at `https://docs.fabricmc.net/sitemap.xml` is reachable (verified). This will populate fresh pages into `data/fabric-site/pages/`. The current crawl found 100 raw pages for fabric-docs vs 56 for fabric-site — the difference may be due to sitemap changes or URL filtering. A fresh crawl will reconcile this.
- **Verify:** After crawl completes, `ls data/fabric-site/pages/ | wc -l` shows the new page count. Logs show successful crawl with no errors.
- **Blockers:** deduplicate-fabric-sites.
- **Risk:** MEDIUM. If the sitemap returns different URLs or some pages fail (4xx/5xx), the page count may differ from 56. Accept any result >= 1 as success; if 0 pages, investigate sitemap structure.

**re-index-fabric-site — Build fresh TF-IDF index for fabric-site**
- **What:** Run `bin/ctl index fabric-site`. This extracts chunks from the re-crawled pages, builds TF-IDF vocabulary, precomputes norms and IDF cache, writes `data/fabric-site/index.json`, and updates `data/sites.json` with the new page_count/chunk_count.
- **Verify:** `bin/ctl stats` shows `fabric-site` with pages > 0 and chunks > 0. `ls data/fabric-site/index.json` exists and is non-empty.
- **Blockers:** re-crawl-fabric-site.
- **Risk:** LOW. The index pipeline is well-tested. If AI enrichment is configured, it will run; skip with `--skip-ai` to keep it fast.

**live-crawl-docxer-docs — Crawl docxer.dev/docs website**
- **What:** The `docxer-docs` site entry in `data/sites.json` has `base_url: https://docxer.dev/docs` and `discover_method: html`. Run `bin/ctl crawl docxer-docs`. This will discover pages from the base_url via HTML link extraction, fetch each page, and save page .json files to `data/docxer-docs/pages/`.
- **Verify:** Crawl completes without errors. `ls data/docxer-docs/pages/ | wc -l` shows pages discovered.
- **Blockers:** None (independent of fabric-site work).
- **Risk:** MEDIUM. If `docxer.dev` is a static site with no cross-linking, the HTML discovery may find only 1 page. In that case, the fallback is to keep the existing static index. Also, the existing sites.json entry has `concurrency: 1` and `request_delay_ms: 0` which is slow and aggressive respectively — consider updating to `concurrency: 2, request_delay_ms: 100` for politeness.

**index-and-verify-all — Index docxer-docs and verify all sites**
- **What:** Run `bin/ctl index docxer-docs`. Then run `bin/ctl stats` to verify all 5 remaining sites (fabric-site, minecraft-wiki-shader, shaderlabs-wiki, sodium-wiki, docxer-docs) have pages > 0, chunks > 0, and valid timestamps. Also verify that the MCP server loads correctly with `bin/mcp` (run for 3 seconds, verify it prints site count > 0, then Ctrl-C).
- **Verify:** `bin/ctl stats` shows all 5 sites with positive page/chunk counts. `bin/mcp` starts and logs "X sites loaded" where X >= 5.
- **Blockers:** live-crawl-docxer-docs and re-index-fabric-site must complete (these are parallel).
- **Risk:** LOW. Stats command is a simple aggregation.

### 5. CRITICAL PATHS & DEPENDENCIES

```
audit-registry (serial, first)
  |
  v
deduplicate-fabric-sites (serial, after audit)
  |
  v
re-crawl-fabric-site (serial, after dedup)
  |
  v
re-index-fabric-site (serial, after crawl)
  |
  +--- (parallel with) ---+
  |                        |
  v                        v
live-crawl-docxer-docs    [waiting]
  |                        |
  v                        v
index-and-verify-all (serial, after both parallel tracks complete)
```

The fabric-site chain (audit -> dedup -> crawl -> index) and docxer-docs chain (crawl) are independent after audit-dedup completes. They can run in parallel if using two terminals, or sequentially if using one.

### 6. ENVIRONMENT & CONFIGURATION

**Required:** Go toolchain (from Makefile — `go 1.26.4`). Already installed and working.

**Commands to build:**
```bash
make build
```

**Config:** `config/config.json` already exists with defaults. The `data/sites.json` file is the source of truth for operations. No environment variables need to change.

**Network requirements:**
- `https://docs.fabricmc.net/sitemap.xml` — verified reachable (HTTP 200)
- `https://docxer.dev/docs` — verified reachable (TCP connect succeeded)

### 7. TESTING STRATEGY

This is a data operations task, not a code change. Verification replaces testing:

| Operation | Verification command | Expected outcome |
|-----------|--------------------|------------------|
| Dedup | `bin/ctl sites list` | fabric-docs absent |
| Re-crawl | `ls data/fabric-site/pages/ \| wc -l` | >= 1 page file |
| Re-index | `bin/ctl stats` | fabric-site has pages > 0, chunks > 0 |
| Live crawl | `ls data/docxer-docs/pages/ \| wc -l` | >= 1 page file (or fallback) |
| Final verification | `bin/ctl stats` | All 5 sites positive |
| MCP integration | `timeout 3 bin/mcp 2>&1` | Logs "X sites loaded" |

### 8. KNOWN RISKS & OPEN QUESTIONS

| Risk | Impact | Mitigation |
|------|--------|-----------|
| fabric sitemap has changed URLs or structure | MEDIUM | Accept any page count >= 1. If 0, check sitemap XML manually with curl |
| docxer.dev HTML discovery finds few pages (no nav links) | MEDIUM | Fallback: keep static index from docs/*.md. Flag for future improvement |
| fabric-site re-crawl overwrites existing pages with worse content | LOW | Re-crawl overwrites page files with same URL. If content is worse, re-run `bin/ctl index` from existing pages (old pages still present in dir until overwritten) |
| docxer-docs entry in sites.json has concurrency=1, delay=0 (slow, potentially rate-limited) | LOW | After crawl, update site config with reasonable values if needed. Not a blocker |
| Removing fabric-docs via `bin/ctl sites remove` may not clean up data/fabric-docs/ directory | LOW | Manual `rm -rf data/fabric-docs/` as part of the todo |
