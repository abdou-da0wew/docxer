---
name: "fix-duplicate-config-types"
description: "Eliminate duplicated Config, AIConfig, and ServeConfig structs between core/types and core/config by canonicalizing into core/types and having core/config import from there."
todos:
  audit-duplicate-divergence: "Document every field difference between the two sets of Config/AIConfig/ServeConfig and verify no behavioral divergence in production flows."
  canonicalize-core-types: "Add missing fields to core/types (CrawlerConfig type + ServeConfig timeout fields); remove orphan Sites field from core/types.Config."
  refactor-core-config: "Import core/types in core/config; remove duplicate Config/AIConfig/ServeConfig structs; retype all functions to use types.Config."
  update-pkg-ai-consumer: "Fix pkg/ai to import AIConfig from core/config directly instead of through the pkg/types alias, ensuring the AI client gets the canonical config shape."
  fix-consumers-dual-import: "Update all packages that import both core/config and core/types to use the unified Config — verify no breakage from removed Sites field and added CrawlerConfig."
  fix-tests-and-harness: "Update tests/harness/config.go and all test files that construct config.Config or reference config.AIConfig/config.ServeConfig directly."
  verify-build-and-vet: "Run make build and go vet ./... — ensure zero compilation errors and zero vet warnings."
  cleanup-and-docs: "Remove dead constants/comments; update PROJECT_LESSONS.md with the resolution pattern for future reference."
mindset: >
  This is a refactor with the strict behavioral contract: the JSON shape of config files
  and env vars must NOT change. Write characterization tests first — snapshot the current
  config loading output (Defaults(), Load("test.json"), LoadMerged()) so you can prove
  the refactor produces identical Config values. Make the smallest possible set of changes
  per commit: one commit to expand core/types, one to gut core/config, one to fix consumers,
  one for tests. At each commit, go vet ./... must pass. If you discover a behavioral
  divergence between the two Config structs, stop and log it — the fix must preserve the
  richer behavior (the core/config version with CrawlerConfig and timeout fields wins).
  Never refactor a type that is also being changed semantically in the same commit.
---

### 1. CONTEXT & OBJECTIVE

**What is the problem?**

Two files define the same three struct types independently:

| Type | `core/types/types.go` (canonical) | `core/config/config.go` (duplicate) |
|------|-----------------------------------|-------------------------------------|
| `Config` | Has `DataDir`, `CacheSize`, `AI`, `Serve`, `Sites []SiteConfig` | Has `DataDir`, `CacheSize`, `AI`, `Serve`, `Crawler CrawlerConfig` |
| `AIConfig` | Same fields as config version | Same fields as types version |
| `ServeConfig` | `Host`, `Port` only | `Host`, `Port`, `ReadTimeout`, `ReadHeaderTimeout`, `WriteTimeout`, `IdleTimeout` |
| `CrawlerConfig` | **Does not exist** | `Concurrency`, `DelayMs`, `TimeoutSec`, `UserAgent` |

This means:
- `core/types` has an orphan `Sites []SiteConfig` field that no config loading path populates
- `core/types.ServeConfig` is missing all timeout fields used by `cmd/serve/main.go`
- `core/types` has no `CrawlerConfig`, so the crawl tuning settings cannot be expressed as a unified config type
- `pkg/types` re-exports `core/types` aliases, so `pkg/ai` gets the incomplete `AIConfig` — luckily it only reads the same subset, but this is fragile
- Any new code that needs both runtime config and domain types must import two packages

**Success condition:**

1. `Config`, `AIConfig`, `ServeConfig` exist in exactly one place: `core/types`
2. `core/config` imports `core/types` and uses `types.Config` throughout
3. All consumers compile with zero changes to their import paths for domain types
4. The JSON serialization shape of config files is unchanged (backward compatible)
5. `make build && go vet ./...` passes

**Out of scope:**

- Renaming the `core/config` package or moving its functions
- Changing the config file format or adding new config features
- Adding behavior (methods) to the types structs
- Refactoring `pkg/types` or its aliasing strategy
- Fixing any unrelated lint or style issues in the files touched

### 2. ARCHITECTURE DECISION

**Chosen approach: Canonicalize in `core/types`, consume from `core/config`.**

Two viable approaches were considered:

| Approach | Pro | Con |
|----------|-----|-----|
| **A. Move everything to `core/config`** — remove Config/AIConfig/ServeConfig from core/types, make pkg/types and all consumers import core/config | Keeps config types with config logic; one source of truth | Breaks pkg/types design (which re-exports types from a single package); forces domain-type consumers (indexer, searcher, storage) to import a config-loading package just for the types; creates a circular risk if core/types ever needs a config type |
| **B. Canonicalize in `core/types`, import from `core/config`** — keep types in core/types, add missing fields, have core/config reference them | Zero import changes for 33 existing core/types consumers; core/config was always meant to be a behavior layer on top of the data types; no circular dependency since core/config currently imports nothing from core/types | core/types gains CrawlerConfig (a runtime config concern) as an exported type; pkg/types re-exports crawl tuning settings alongside domain types |

**Why B is the right choice:**

1. `core/types` already has 33 importers — changing those paths creates massive diff churn for no behavioral benefit
2. `core/config` is a behavior package (load, merge, defaults, env overrides) — it is architecturally correct for it to depend on `core/types`, not the reverse
3. `pkg/types` is a re-export facade; adding one more type alias (CrawlerConfig) to it is a trivial change
4. The `Sites []SiteConfig` field in core/types.Config is a genuine bug — it was never populated by config loading; removing it is technically a behavioral change but only for dead code

**Data flow after the fix:**

```
config.json
    |
    v
core/config.Load() --- produces ---> *types.Config
                                         |
                    +--------------------+--------------------+
                    |                    |                    |
                    v                    v                    v
              cmd/ctl/main.go     cmd/serve/main.go     scopes/doc.crawler/
              (uses cfg.AI,       (uses cfg.Serve,      (uses cfg.Crawler
               cfg.Serve,          cfg.DataDir)          for concurrency,
               cfg.DataDir)                              delay, timeout)

core/types.Config holds all fields. core/config is the only place that
populates them. Consumers never reach into core/config for type definitions.
```

### 3. FILE/DIRECTORY STRUCTURE

Only two source files are structurally changed. All other changes are import path adjustments in consumers.

```
core/
├── types/
│   └── types.go          # MODIFIED — Add CrawlerConfig, add ServeConfig timeouts,
│                          #             remove Config.Sites field
├── config/
│   └── config.go          # MODIFIED — Remove duplicate Config/AIConfig/ServeConfig;
│                          #             import core/types; update all function sigs to
│                          #             use types.Config; keep CrawlerConfig (it's now
│                          #             an alias to types.CrawlerConfig or removed entirely)
│
pkg/
├── ai/
│   └── ai.go              # MODIFIED — Import path for AIConfig (via pkg/types or direct)
│
tests/
├── harness/
│   └── config.go          # MODIFIED — Uses coreconfig.Config -> types.Config
│   └── data.go            # NO CHANGE — only uses domain types
```

Unchanged, but verified not to break:
- `pkg/types/types.go` — type aliases to core/types still work
- All `scopes/`, `mergers/`, `flows/`, `cmd/` files — import paths unchanged

### 4. DETAILED TODO BREAKDOWN

---

**audit-duplicate-divergence** — Document field differences and verify no behavioral divergence

- **What:** Create a characterization test in a scratch file (not committed) that:
  1. Calls `config.Defaults()` and JSON-marshals the result
  2. Creates a `types.Config` literal with the same values and JSON-marshals it
  3. Diffs the two JSON outputs
  4. Explicitly lists every field present in one but not the other
- **Files to examine:** `core/types/types.go:155-179`, `core/config/config.go:19-47`
- **Specific divergence checklist:**
  - `types.Config.Sites` — is any code path actually populating this? Check `store.AddSite` and `config.Load` — answer: no, `Sites` is dead data
  - `config.Config.Crawler` — verify it is used by `scopes/doc.crawler/crawler.go`'s `NewCrawler` (line 79) — answer: yes, but via `cfg.Crawler.Concurrency` etc.
  - `config.ServeConfig.ReadTimeout` — used in `cmd/serve/main.go:121`
  - Any JSON tag or omitempty differences between the two sets
- **Verify:** Printed diff showing the two structs are semantically equivalent after merging, with the note that `types.Config.Sites` is the only orphan
- **Risk:** LOW — purely analytical, no file changes

---

**canonicalize-core-types** — Add missing fields to core/types, remove orphan Sites

- **What** (all changes in `core/types/types.go`):
  1. Add `CrawlerConfig` struct with fields `Concurrency int`, `DelayMs int`, `TimeoutSec int`, `UserAgent string` — JSON tags matching `core/config/config.go:12-16`
  2. Add timeout fields to `ServeConfig`: `ReadTimeout`, `ReadHeaderTimeout`, `WriteTimeout`, `IdleTimeout` — all `time.Duration` with `json:"...,omitempty"`
  3. Remove `Sites []SiteConfig \`json:"sites"\`` from the `Config` struct
- **Verify:** `go vet ./core/types/...` passes
- **Blockers:** None
- **Risk:** LOW — pure addition of fields, no consumers break from additions; removing `Sites` could break anything that does `cfg.Sites` — we will check in audit step first (answer: nothing does)

---

**refactor-core-config** — Import core/types, remove duplicates

- **What** (all changes in `core/config/config.go`):
  1. Add import: `"github.com/neowspack/docxer/core/types"`
  2. Delete the entire `Config` struct definition (lines 19-25)
  3. Delete the entire `AIConfig` struct definition (lines 27-38)
  4. Delete the entire `ServeConfig` struct definition (lines 40-47)
  5. Change `Defaults()` return type from `*Config` to `*types.Config` — body stays the same but references `types.Config{}`, `types.AIConfig{}`, `types.ServeConfig{}`
  6. Change `Load(path string)` return type from `(*Config, error)` to `(*types.Config, error)` — update variable types
  7. Change `LoadMerged()` return type from `*Config` to `*types.Config`
  8. Change `loadFileInto(path string, target *Config)` -> `target *types.Config`
  9. Change `Merge(base, override *Config)` -> `*types.Config`
  10. Change all `mergeAI`, `mergeServe`, `mergeCrawler` signatures to use `types.AIConfig`, `types.ServeConfig`, `types.CrawlerConfig`
  11. Change `applyEnvOverrides(cfg *Config)` -> `*types.Config`
  12. Keep `CrawlerConfig` struct in this file BUT change it to a type alias: `type CrawlerConfig = types.CrawlerConfig` OR remove it entirely since the canonical one is now in core/types — decision: remove it, update all internal references to `types.CrawlerConfig`
  13. Keep the directory helper functions unchanged (`GlobalDocDir`, `LocalDocDir`, etc.)
- **Verify:** `go build ./core/config/...` passes
- **Blockers:** `canonicalize-core-types` must be done first (core/types must have the types before core/config can import them)
- **Risk:** MEDIUM — every function signature changes. Must be careful that the JSON serialization behavior is identical. The `Defaults()` function must produce the exact same JSON bytes as before.

---

**update-pkg-ai-consumer** — Ensure pkg/ai still compiles

- **What:**
  1. `pkg/ai/ai.go` imports `"github.com/neowspack/docxer/pkg/types"` and uses `types.AIConfig` (line 278). Since `pkg/types` aliases `coretypes.AIConfig`, and we're keeping `AIConfig` in `core/types`, this import path continues to work unchanged.
  2. No changes needed to `pkg/types/types.go` — the type alias `type AIConfig = coretypes.AIConfig` remains valid.
  3. However, verify that `pkg/types` does NOT need to re-export `CrawlerConfig`. Check if any consumer of `pkg/types` needs it — answer: no current consumer does.
- **Verify:** `go build ./pkg/ai/...` passes
- **Blockers:** `canonicalize-core-types`
- **Risk:** LOW — this is a verification step, not a change step

---

**fix-consumers-dual-import** — Update packages that import both core/config and core/types

- **What:** These 5 packages import both and may need attention:
  1. `cmd/ctl/main.go` — imports `config` and `types`. Uses `config.Config` for the cfg var (line 35, 253, 350). Uses `types.SiteConfig`, `types.SearchResult`. No change needed — both types are now in core/types, and config.Config IS types.Config.
  2. `cmd/serve/main.go` — imports `config` and `types`. Uses `config.Config` for cfg var (line 30, 50). Uses `types.SiteConfig`, `types.Stats`, `types.SearchResult`. The serve handler already accesses `cfg.Serve.ReadTimeout` (line 121) — this was only in core/config before, now it's also in core/types. No import changes needed.
  3. `flows/full-workflow.go` — imports `config` and `types`. Uses `config.Config` and `types.SiteConfig`. No change needed.
  4. `scopes/doc.crawler/crawler.go` — imports `config` and `types`. Stores `*config.Config` (line 65). Passes `types.SiteConfig` to methods (line 113). No change needed.
  5. `tests/harness/config.go` — imports `coreconfig` and `coretypes`. Uses `coreconfig.Config` (line 14), `coreconfig.AIConfig` (line 48), `coreconfig.ServeConfig` (line 53), `coretypes.SiteConfig` (line 27). No import changes needed since config now IS types.
- **Specific compile risk check:** Any code that constructed `config.ServeConfig{}` directly with positional or field-name values must be checked. In `tests/harness/config.go:53`, `coreconfig.ServeConfig{Host: "127.0.0.1", Port: 9999}` — this does NOT set timeout fields, which is fine (zero values = defaults). After the refactor, `coreconfig.ServeConfig` no longer exists; it's `coretypes.ServeConfig` — but the tests import `coreconfig` (not `coretypes`) for config. Since `coreconfig` no longer defines ServeConfig, the test must either:
  - Use `coretypes.ServeConfig` directly (adds an import), or
  - Use the config package's `Defaults()` and override only the fields needed
  - **Decision:** Update `tests/harness/config.go` to use `coretypes.ServeConfig` directly, adding the `coretypes` import
- **Verify:** `go build ./cmd/... ./flows/... ./scopes/...` passes
- **Blockers:** `refactor-core-config`
- **Risk:** LOW-MEDIUM — the test harness has direct struct construction that must be updated

---

**fix-tests-and-harness** — Update all test files

- **What:**
  1. `tests/harness/config.go`:
     - `DefaultTestConfig` function body uses `coreconfig.AIConfig{...}` and `coreconfig.ServeConfig{...}` — change to `coretypes.AIConfig` and `coretypes.ServeConfig`
     - Add import for `coretypes` (may already be imported; verify)
  2. `tests/suites/unit/core_config_test.go` — imports `core/config`. Verify all `config.Config`, `config.AIConfig`, `config.ServeConfig` references still compile (they will, since these types now alias core/types types via the refactored core/config... wait, no. After the refactor, core/config no longer DEFINES these types. So any test that does `config.ServeConfig{...}` will fail.
     - Read this file. Replace `config.ServeConfig{...}` with `coretypes.ServeConfig{...}` and `config.AIConfig{...}` with `coretypes.AIConfig{...}` as needed.
     - `config.Defaults()` and `config.Load()` still return `*types.Config`, which is compatible.
  3. `tests/suites/unit/flows_test.go` — imports `config` and `coretypes`. Verify.
  4. `tests/suites/unit/scopes_crawler_crawl_test.go` — imports `config`. Verify.
  5. `tests/runner/config.go` — test registry metadata, no type usage.
  6. `tests/harness/data.go` — only uses `coretypes.SiteIndex`, `coretypes.Chunk`, etc. No change needed.
- **Action:** Run `grep -rn 'config\.\(Config\|AIConfig\|ServeConfig\)' tests/` to find every reference that constructs or names the now-removed types.
- **Verify:** `make test-unit` passes
- **Blockers:** `refactor-core-config`, `fix-consumers-dual-import`
- **Risk:** MEDIUM — must find every test that constructs these types by name

---

**verify-build-and-vet** — Full compilation and static analysis gate

- **What:**
  1. Run `make build` — compiles all 5 binaries
  2. Run `go vet ./...` — zero warnings
  3. Run `make test-unit` — all unit tests pass
  4. Run `make lint` — zero issues
- **Verify:** All four commands exit 0
- **Blockers:** All previous todos
- **Risk:** LOW — purely verification

---

**cleanup-and-docs** — Final hygiene

- **What:**
  1. Remove any dead `Sites`-related constants or comments in `core/types/types.go` (if the `SiteConfigFile` type still serves a purpose — it does, it's used by `tests/harness/config.go`)
  2. Add entry to `PROJECT_LESSONS.md` documenting:
     - That Config/AIConfig/ServeConfig canonically live in `core/types`
     - That `core/config`'s job is to populate them (not define them)
     - Why the duplication happened (circular import concern that never materialized)
  3. Remove the scratch characterization test file (not committed)
- **Verify:** `git diff` shows only intended changes
- **Blockers:** All previous todos
- **Risk:** LOW

### 5. CRITICAL PATHS & DEPENDENCIES

**Dependency graph of todos:**

```
audit-duplicate-divergence
    |
    v
canonicalize-core-types
    |
    v
refactor-core-config ----+----> update-pkg-ai-consumer (verification only)
    |                    |
    |                    +----> fix-consumers-dual-import
    |                    |
    v                    v
fix-tests-and-harness   (converge here)
    |
    v
verify-build-and-vet
    |
    v
cleanup-and-docs
```

**Spine (must be serial):**
1. `audit-duplicate-divergence` — must run first to know exactly what changed
2. `canonicalize-core-types` — must run before `refactor-core-config` because core/config needs the types
3. `refactor-core-config` — must run before fixing consumers and tests
4. `verify-build-and-vet` — final gate

**Parallelizable:**
- `update-pkg-ai-consumer` and `fix-consumers-dual-import` can run in parallel after `refactor-core-config`
- `fix-tests-and-harness` can start as soon as `refactor-core-config` is done, but may overlap with consumer fixes
- `cleanup-and-docs` can start while `verify-build-and-vet` runs

**Files with highest breakage risk (read all before starting):**
- `tests/harness/config.go` — constructs config types directly
- `tests/suites/unit/core_config_test.go` — likely constructs config types
- `tests/suites/unit/flows_test.go` — imports both, may construct types

### 6. ENVIRONMENT & CONFIGURATION

No new environment variables. No new dependencies.

**Commands to run during execution:**

```bash
# Verify current state compiles (baseline)
make build
go vet ./...

# After each todo, verify the package compiles
go build ./core/types/...
go build ./core/config/...
go build ./cmd/...
go build ./pkg/...

# Final gate
make build && go vet ./... && make test-unit
```

**No changes to:**
- `go.mod` or `go.sum`
- `.env.example`
- `Makefile`
- CI configuration
- Docker or deployment configs

### 7. TESTING STRATEGY

**Characterization test (scratch, not committed):**
Before any changes, write a temp test that:
- Calls `config.Defaults()`, marshals to JSON, prints the result
- Constructs the equivalent `types.Config` literal, marshals to JSON, prints the result
- Diffs the two to document the exact behavioral differences

This test is throwaway — its purpose is to inform the refactor, not to persist.

**Existing tests that must pass:**
- `make test-unit` — all unit tests
- `go vet ./...` — zero warnings

**What to unit test for this change:**
- `core/config` test: verify `Defaults()`, `Load()`, `LoadMerged()` produce the same JSON output before and after the refactor
- The config file format is the backward-compatibility contract — this is already covered by existing `core_config_test.go`

**What NOT to test (covered by compilation):**
- That all packages still compile — `go build ./...` proves this
- That type aliases resolve — compilation proves this

**Minimum acceptance:**
- `go build ./...` passes
- `go vet ./...` passes
- `make test-unit` passes

### 8. DEPLOYMENT PLAN

This is a compile-time refactor with zero runtime behavior change. Deployment is trivial:

1. Build all binaries: `make build`
2. Run existing tests: `make test-all`
3. Smoke test: start `bin/serve`, hit `/api/v2/health`
4. No config file migration needed — JSON shape is identical
5. No database migration needed
6. No environment variable changes

**Rollback:** `git revert` the merge commit. Zero data risk.

### 9. KNOWN RISKS & OPEN QUESTIONS

| Risk | Impact | Mitigation |
|------|--------|------------|
| `core/types` now exports `CrawlerConfig` which is a runtime-config concern, polluting the domain types package | LOW — CrawlerConfig is a pure data struct (4 fields), not behavior. It belongs alongside the Config struct it's embedded in. | Document in the commit message that this is an intentional architectural choice. |
| Removing `Sites []SiteConfig` from `types.Config` breaks something that serializes/deserializes Config with sites in the JSON | LOW — grep shows zero production code accessing `cfg.Sites`. The `SiteConfigFile` type (`type SiteConfigFile struct { Sites []SiteConfig }`) exists separately for the sites.json format. | Audit step confirms zero consumers. If a consumer is found, add the field back (it's just dead data, not harmful). |
| Test files construct `config.ServeConfig{}` or `config.AIConfig{}` with positional initialization, which still works via alias | MEDIUM — if tests do `config.ServeConfig{host, port}`, and after refactor ServeConfig has 6 fields, the positional init breaks. | Fix all test constructors to use named field initialization. Audit step catches these. |
| The JSON `omitempty` behavior of `time.Duration` fields differs from string fields — `time.Duration` serializes as a number of nanoseconds | LOW but needs verification. The `core/config.ServeConfig` already uses `time.Duration` with `json:"...,omitempty"`, so the JSON shape is already fixed. No change. | Verify that `config.Defaults()` marshals to exactly the same JSON bytes before and after. |
| `pkg/types` re-exports `CrawlerConfig` transitively, and some consumer of `pkg/types` starts using it incorrectly | LOW — no consumer of `pkg/types` currently references `CrawlerConfig`. The alias is additive, not breaking. | Add a comment in `pkg/types/types.go` noting CrawlerConfig is a runtime config type. |





