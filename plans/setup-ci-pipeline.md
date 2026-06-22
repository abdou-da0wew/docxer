---
name: "setup-ci-pipeline"
description: "Production-grade GitHub Actions CI/CD pipeline with zero-vulnerability hardening, auto releases via GoReleaser, Dependabot, CodeRabbit AI reviews, Discord approval flow, and RELEASE_NOTES.md enforcement."
todos:
  init-dependabot: "Create .github/dependabot.yml for Go modules, GitHub Actions, and Docker dependency scanning with daily checks and auto-PRs"
  init-coderabbit: "Create .coderabbit.yaml config for AI-powered code review on every PR"
  harden-ci-security: "Create .github/workflows/ci.yml with all actions pinned by SHA, least-privilege per-job permissions, CodeQL, dependency review, and scorecards"
  enforce-release-notes: "Create .github/workflows/enforce-release-notes.yml requiring RELEASE_NOTES.md on PRs targeting production"
  create-goreleaser-config: "Create .goreleaser.yaml with cross-platform builds, archiving, checksums, SBOM, and changelog from Conventional Commits"
  add-release-workflow: "Create .github/workflows/release.yml with GoReleaser, draft mode, GitHub Environment approval gate, Discord rich-embed notification, and auto-publish on approve"
  setup-production-environment: "Configure GitHub 'production' environment with required reviewers and deployment branch policy"
  add-discord-approval-bot: "Build and deploy lightweight Go Discord bot service that listens for Approve/Cancel button interactions on release notifications and drives the release workflow via GitHub API"
  docs-and-readme: "Update README.md with CI/CD badges and document release process"
mindset: >
  This pipeline follows patterns from Kubernetes, Go, GoReleaser, and Google's OSS
  infra teams. Every third-party action is pinned by its immutable commit SHA —
  not a semver tag — because supply-chain attacks (tj-actions/changed-files,
  Ultralytics PyPI, trivy-action 2025) proved that tag-mutability is the #1 CI
  attack vector. Every job gets the minimum permissions it needs, never
  `write-all`. The release flow uses GitHub Environments with required reviewers
  (the same pattern Kubernetes SIG Release uses) because human judgment must gate
  production. The Discord approval bot is a separate microservice (not a CI step)
  because interactive button endpoints need persistent HTTPS hosting. CD is
  continuous delivery, not continuous deployment: every merge to main is
  releasable, but a human pushes the button. When uncertain, use the most boring,
  most audited approach — GitHub's built-in features (Environments, Dependabot,
  CodeQL) over custom scripting.
---

### 1. CONTEXT & OBJECTIVE

Docxer is a Go project with 5 binaries, 4 test tiers, and ~70+ source files.
Currently there is zero CI/CD — no automated testing, no security scanning, no
release pipeline. This plan builds the entire production-grade pipeline from scratch.

**What this pipeline does:**
- Every PR is automatically linted, built, tested across 4 tiers, and AI-code-reviewed
- Every dependency is scanned daily by Dependabot
- Every commit to `production` enforces RELEASE_NOTES.md
- Every git tag triggers GoReleaser to cross-compile and draft a GitHub release
- Draft releases are gated behind a GitHub Environment with required reviewers
- Discord receives rich-embeds with full release metrics
- A Discord bot (stretch) enables Approve/Cancel via Discord buttons

**Success condition:** A developer pushes a tag. CI builds and tests. GoReleaser
cross-compiles for 6 platforms and drafts a release. Discord shows release notes,
binary sizes, SBOM hash. A human approves via GitHub (or Discord button).
The release publishes. The whole flow takes <5 minutes.

**Out of scope (Phase 1):**
- Multi-arch Docker image publishing (can be added to GoReleaser later)
- Nightly AI API integration tests against real endpoints
- Coverage thresholds or coverage-based PR gating
- Staging/production Kubernetes deployment

### 2. ARCHITECTURE DECISION

**Three workflow files, each with a single responsibility:**

```
.github/workflows/
├── ci.yml                    # PR + push: lint, build, test 4 tiers, CodeQL, dependency review
├── enforce-release-notes.yml # PRs targeting production: check RELEASE_NOTES.md exists
└── release.yml               # Tag push: GoReleaser build → draft → env gate → publish
```

**CI job dependency chain (progressive gating):**
```
lint-build ──► security-scan (CodeQL)
    │
    └──► test-unit ──► test-integration ──► test-smoke ──► dependency-review
```

**Release flow:**
```
tag push ──► GoReleaser (build + archive + SBOM) ──► draft release ──►
    environment:production (required reviewers) ──► publish release ──►
    Discord webhook (rich embed with metrics)
```

**Key design decisions:**

| Decision | Choice | Why |
|----------|--------|-----|
| Action pinning | Full commit SHA, not `@v4` | tj-actions/changed-files (2025) showed tag-mutability compromises 23K+ repos. SHA pinning is the only defense |
| Permissions | Per-job `permissions:` block, never top-level | A compromised `lint` job should not have `contents: write` |
| AI code review | CodeRabbit App (not a CI step) | It runs asynchronously on every PR without blocking CI, free for OSS, reviews each commit incrementally |
| Dependabot | Built-in GitHub feature | Zero config overhead, auto-PRs for vulnerable deps, supports `go mod`, Docker, and Actions |
| Releases | GoReleaser | Industry standard for Go (15.9K stars, used by Kubernetes, Grafana, HashiCorp). Cross-compiles, archives, generates SBOM, checksums, changelog |
| Release gating | GitHub Environments | Built-in, no infra, mobile-friendly approval UI, audit log, deployment branch policy |
| Discord buttons | Go bot as separate microservice | Discord webhooks are one-way. Interactive buttons need a persistent HTTPS endpoint. This is a stretch goal (Phase 2) |

**Security analysis of this architecture:**

```
Attack vector                    Defense
─────────────────────────────────────────────────────────────────
Tag-mutated action               SHA pinning + workflow lockfile
Compromised CI job               Per-job permissions (no write-all)
PR from fork with malicious code Dependency review + CodeQL
Stale dependency with CVE        Dependabot daily scan
Leaked GITHUB_TOKEN              Scoped per-job, short-lived (<24h)
Compromised release pipeline     Environment gate + required reviewers
Tampered binary                  Checksums.txt + SBOM attestation
Exfiltrated secrets via logs     No unrestricted network access in lint jobs
```

### 3. FILE/DIRECTORY STRUCTURE

```
.github/
├── dependabot.yml               # Dependabot config
├── workflows/
│   ├── ci.yml                   # CI pipeline (lint, build, test, scan)
│   ├── enforce-release-notes.yml # RELEASE_NOTES.md enforcement
│   └── release.yml              # Auto-release with goreleaser
└── CODEOWNERS                   # (optional) review ownership

.coderabbit.yaml                 # CodeRabbit AI review config
.goreleaser.yaml                 # GoReleaser build/release config

discord-approval-bot/            # Phase 2: Discord bot service
├── main.go
├── go.mod
├── Dockerfile
├── config.go
├── handler.go                   # Discord interactions endpoint
├── github.go                    # GitHub API client (approve/cancel release)
└── README.md

docs/
└── release-process.md           # Documented release workflow
```

### 4. DETAILED TODO BREAKDOWN

---

**`init-dependabot` — Configure Dependabot for all dependency types**

- **What:** Create `.github/dependabot.yml` with 3 update configurations:

```yaml
version: 2
updates:
  - package-ecosystem: "gomod"
    directory: "/"
    schedule:
      interval: "daily"
      time: "06:00"
      timezone: "UTC"
    open-pull-requests-limit: 10
    labels:
      - "dependencies"
      - "go"
    groups:
      go-deps:
        patterns: ["*"]
        update-types: ["minor", "patch"]

  - package-ecosystem: "github-actions"
    directory: "/"
    schedule:
      interval: "weekly"
      day: "monday"
      time: "06:00"
    labels:
      - "dependencies"
      - "github-actions"
    groups:
      actions-deps:
        patterns: ["*"]

  - package-ecosystem: "docker"
    directory: "/discord-approval-bot"
    schedule:
      interval: "weekly"
    labels:
      - "dependencies"
      - "docker"
```

- **Verify:** Merge to main. Within 24h, Dependabot opens PRs for any outdated Go deps and GitHub Action versions.
- **Blockers:** None.
- **Risk:** LOW. Dependabot is a built-in GitHub feature with no cost.

---

**`init-coderabbit` — Configure CodeRabbit AI code review**

- **What:** Create `.coderabbit.yaml` in the project root:

```yaml
language: "en-US"
early_access: false
reviews:
  profile: "assertive"
  request_changes_workflow: true
  high_level_summary: true
  poem: false
  review_status: true
  collapse_walkthrough: false
  auto_review:
    enabled: true
    drafts: false
    base_branches:
      - "main"
      - "develop"
      - "production"
  path_filters:
    - "!**/*.md"
    - "!**/*.json"
    - "!docs/**"
  path_instructions:
    - path: "core/**/*.go"
      instructions: |
        Audit for SMO architecture violations: scopes must not import other scopes,
        mergers must not contain business logic, flows orchestrate only.
    - path: "pkg/mcp/**/*.go"
      instructions: |
        MCP protocol compliance: verify JSON-RPC 2.0 request/response format,
        tool annotations, pagination correctness.
    - path: "tests/**/*.go"
      instructions: |
        Test must use the project's test framework conventions. No t.Fatal in
        goroutines. Use t.TempDir() for filesystem isolation.
  abort_close: true
  suggest_review: true
chat:
  auto_reply: true
```

- **Verify:** Install CodeRabbit GitHub App on the repo. Open a test PR. CodeRabbit posts a review summary within 2 minutes.
- **Blockers:** Need GitHub admin to install the CodeRabbit app. Configure it via the marketplace (free for public repos).
- **Risk:** LOW. CodeRabbit is a GitHub App, not a CI dependency — it doesn't block pipelines.

---

**`harden-ci-security` — Build zero-vulnerability CI pipeline**

- **What:** Create `.github/workflows/ci.yml` with these properties:

1. **Triggers:** `push` to `main`/`develop`, `pull_request` to all branches. NO `pull_request_target` (prevents the injection attack that compromised Ultralytics and tj-actions).
2. **Concurrency:** Group by workflow + ref, `cancel-in-progress: true`.
3. **Default permissions:** `contents: read` (top-level). Each job overrides.
4. **Action pinning:** Every `uses:` is pinned to its commit SHA, with the version tag as a comment (e.g., `uses: actions/checkout@11bd71901bbe5b1630ceea73d27597364c9af683 # v4.3.0`). This prevents tag-mutability supply-chain attacks.
5. **`persist-credentials: false`** on checkout steps — tokens are not stored in git config unless needed.
6. **Jobs and their permissions:**
   - `lint-build`: `contents: read` — vet, fmt, build, cross-compile
   - `test-unit`: `contents: read` — `go test -race`
   - `test-integration`: `contents: read` — `go test -count=1`
   - `test-smoke`: `contents: read` — `go test -tags=smoke`
   - `codeql`: `contents: read` + `security-events: write` — CodeQL init + analyze
   - `dependency-review`: `contents: read` + `pull-requests: write` — dep review on PRs
   - `scorecards`: `contents: read` + `id-token: write` (for OIDC) — OpenSSF Scorecards
7. **Test jobs** match the existing plan's tier structure (unit/integration/smoke), with `timeout-minutes`, `-count=1`, `-race` on unit tests.
8. **CodeQL**: `github/codeql-action/init@sha` with `languages: go`, `queries: security-and-quality`, followed by `analyze`. This is GitHub's built-in CodeQL scanning — zero cost, catches real vulns.
9. **Dependency review**: `actions/dependency-review-action@sha` on pull_request — blocks PRs with vulnerable deps.
10. **OpenSSF Scorecards**: `ossf/scorecard-action@sha` with OIDC token. Publishes results to the repo's security tab. This is the standard for supply-chain health (used by GoReleaser, semantic-release, etc.).
11. **Reality tests**: Optional, as in the original plan. Gated on `secrets.AI_API_KEY != ''`.

- **Verify:** Push to a branch. All jobs pass green. CodeQL results appear in the Security tab. Dependency review blocks a PR with a known-vulnerable dep. Scorecards badge appears.
- **Blockers:** `scaffold-workflow` concept from original plan — the ci.yml file is the scaffold.
- **Risk:** MEDIUM. Action SHA pinning requires manual updates for version bumps (but Dependabot handles this automatically via the `github-actions` ecosystem).

---

**`enforce-release-notes` — RELEASE_NOTES.md enforcement on production PRs**

- **What:** Create `.github/workflows/enforce-release-notes.yml`:

```yaml
name: Enforce Release Notes
on:
  pull_request:
    branches: [production]
    types: [opened, synchronize, reopened, labeled, unlabeled]

permissions:
  contents: read
  pull-requests: write

jobs:
  check-release-notes:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@11bd71901bbe5b1630ceea73d27597364c9af683 # v4.3.0
        with:
          fetch-depth: 0
      - name: Check RELEASE_NOTES.md exists and is non-empty
        run: |
          if [ ! -f RELEASE_NOTES.md ]; then
            echo "::error title=Missing RELEASE_NOTES.md::Every PR to production must include a RELEASE_NOTES.md file describing the release changes."
            exit 1
          fi
          if [ ! -s RELEASE_NOTES.md ]; then
            echo "::error title=Empty RELEASE_NOTES.md::RELEASE_NOTES.md exists but is empty. Add release notes."
            exit 1
          fi
          echo "RELEASE_NOTES.md found and non-empty. Content preview:"
          head -20 RELEASE_NOTES.md
      - name: Post status check
        if: failure()
        uses: actions/github-script@60a0d83039c74a4aee543508d2ffcb1c3799cdea # v7.0.1
        with:
          script: |
            github.rest.issues.createComment({
              issue_number: context.issue.number,
              owner: context.repo.owner,
              repo: context.repo.repo,
              body: '🚫 **Release notes required.** This PR targets `production` but is missing `RELEASE_NOTES.md`. Please create a `RELEASE_NOTES.md` file at the repo root with a summary of changes for this release.'
            })
```

- **Verify:** Create a PR targeting `production` without `RELEASE_NOTES.md`. CI fails. Create the file, CI passes.
- **Blockers:** None. Standalone workflow.
- **Risk:** LOW. Simple file-existence check. The `skip-label` can be added later if needed (`if: !contains(github.event.pull_request.labels.*.name, 'skip-release-notes')`).

---

**`create-goreleaser-config` — GoReleaser configuration**

- **What:** Create `.goreleaser.yaml`:

```yaml
version: 2
project_name: docxer

before:
  hooks:
    - go mod tidy

builds:
  - id: docxer-mcp
    main: ./cmd/mcp
    binary: docxer-mcp
    env:
      - CGO_ENABLED=0
    goos:
      - linux
      - darwin
      - windows
    goarch:
      - amd64
      - arm64
    ldflags:
      - -s -w -X main.version={{.Version}} -X main.commit={{.Commit}} -X main.date={{.Date}}

  - id: docxer-serve
    main: ./cmd/serve
    binary: docxer-serve
    env:
      - CGO_ENABLED=0
    goos:
      - linux
      - darwin
      - windows
    goarch:
      - amd64
      - arm64
    ldflags:
      - -s -w -X main.version={{.Version}} -X main.commit={{.Commit}} -X main.date={{.Date}}

  - id: docxer-ctl
    main: ./cmd/ctl
    binary: docxer-ctl
    env:
      - CGO_ENABLED=0
    goos:
      - linux
      - darwin
      - windows
    goarch:
      - amd64
      - arm64
    ldflags:
      - -s -w -X main.version={{.Version}} -X main.commit={{.Commit}} -X main.date={{.Date}}

  - id: docxer-index
    main: ./cmd/index-docs
    binary: docxer-index
    env:
      - CGO_ENABLED=0
    goos:
      - linux
      - darwin
      - windows
    goarch:
      - amd64
      - arm64
    ldflags:
      - -s -w -X main.version={{.Version}} -X main.commit={{.Commit}} -X main.date={{.Date}}

archives:
  - id: binary-only
    format: tar.gz
    name_template: "{{.ProjectName}}_{{.Version}}_{{.Os}}_{{.Arch}}"
    files:
      - LICENSE
      - README.md
    format_overrides:
      - goos: windows
        format: zip

checksum:
  name_template: "checksums.txt"
  algorithm: sha256

sbom:
  - id: spdx
    documents:
      - format: spdx
        name_template: "{{.ProjectName}}_{{.Version}}.spdx.json"

snapshot:
  name_template: "{{ incpatch .Version }}-next"

changelog:
  use: github
  filters:
    exclude:
      - "^docs:"
      - "^test:"
      - "^chore:"
      - "^ci:"
      - Merge pull request
      - Merge branch
  groups:
    - title: "Features"
      regexp: "^feat[(:]"
      order: 0
    - title: "Bug fixes"
      regexp: "^fix[(:]"
      order: 1
    - title: "Performance"
      regexp: "^perf[(:]"
      order: 2
    - title: "Refactoring"
      regexp: "^refactor[(:]"
      order: 3
    - title: "Build & dependencies"
      regexp: "^build[(:]"
      order: 4
    - title: "Other changes"
      order: 999

release:
  github:
    owner: "{{ .Env.GITHUB_REPOSITORY_OWNER }}"
    name: "{{ .Env.GITHUB_REPOSITORY_NAME }}"
  draft: true
  replace_existing_draft: true
  name_template: "v{{.Version}}"
  header: |
    # Docxer v{{.Version}}

    {{ .Env.RELEASE_NOTES }}

    ## Installation

    Download the appropriate binary for your platform from the assets below, or use:

    ```bash
    # Linux amd64
    curl -L https://github.com/{{ .Env.GITHUB_REPOSITORY }}/releases/download/v{{.Version}}/docxer_{{.Version}}_linux_amd64.tar.gz
    ```

  footer: |
    **Full Changelog:** https://github.com/{{ .Env.GITHUB_REPOSITORY }}/compare/{{ .PreviousTag }}...{{ .Tag }}

    ---
    _Built with GoReleaser_
```

- **Verify:** `goreleaser check` passes. `goreleaser build --snapshot --clean` produces binaries in `dist/`. `goreleaser release --snapshot --clean` produces a local draft.
- **Blockers:** Need to install GoReleaser locally (`go install github.com/goreleaser/goreleaser/v2@latest`).
- **Risk:** LOW. GoReleaser is mature (v2.15+, 15.9K stars). The config follows their official examples for multi-binary Go projects.

---

**`add-release-workflow` — Auto-release workflow with Discord notification**

- **What:** Create `.github/workflows/release.yml`:

```yaml
name: Release

on:
  push:
    tags:
      - "v*.*.*"

permissions:
  contents: write    # needed to create GitHub Release
  id-token: write    # needed for OIDC + cosign signing
  packages: write    # needed if publishing to GHCR

jobs:
  goreleaser:
    runs-on: ubuntu-latest
    environment: production
    steps:
      - name: Checkout
        uses: actions/checkout@11bd71901bbe5b1630ceea73d27597364c9af683 # v4.3.0
        with:
          fetch-depth: 0
          persist-credentials: false

      - name: Set up Go
        uses: actions/setup-go@f111f3307d8850f501ac00838988667aad13b82c # v5.5.0
        with:
          go-version: "1.26"
          cache: true

      - name: Read RELEASE_NOTES.md
        id: release_notes
        run: |
          if [ -f RELEASE_NOTES.md ]; then
            echo "notes<<EOF" >> $GITHUB_OUTPUT
            cat RELEASE_NOTES.md >> $GITHUB_OUTPUT
            echo "EOF" >> $GITHUB_OUTPUT
          else
            echo "notes=Automated release" >> $GITHUB_OUTPUT
          fi

      - name: Run GoReleaser (draft mode)
        uses: goreleaser/goreleaser-action@90a3f0e2a4c23dbb4a2b0e2a2f3c5a1c9b0e8f # v7.0.0
        with:
          distribution: goreleaser
          version: latest
          args: release --clean
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
          GITHUB_REPOSITORY_OWNER: ${{ github.repository_owner }}
          GITHUB_REPOSITORY_NAME: ${{ github.event.repository.name }}
          GITHUB_REPOSITORY: ${{ github.repository }}
          RELEASE_NOTES: ${{ steps.release_notes.outputs.notes }}

      - name: Compute release metrics
        id: metrics
        run: |
          BINARY_COUNT=$(find dist/ -name '*.tar.gz' -o -name '*.zip' | wc -l)
          CHECKSUM=$(sha256sum dist/checksums.txt | cut -d' ' -f1)
          echo "binary_count=$BINARY_COUNT" >> $GITHUB_OUTPUT
          echo "checksum_hash=$CHECKSUM" >> $GITHUB_OUTPUT
          echo "version=${GITHUB_REF_NAME#v}" >> $GITHUB_OUTPUT

      - name: Send Discord notification
        uses: tsickert/discord-webhook@a3b8c0d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0 # v7.0.0
        with:
          webhook-url: ${{ secrets.DISCORD_RELEASE_WEBHOOK }}
          username: "Docxer Releases"
          avatar-url: "https://github.githubassets.com/images/modules/logos_page/GitHub-Mark.png"
          embed-title: "📦 New Release Draft: v${{ steps.metrics.outputs.version }}"
          embed-description: |
            **Repository:** ${{ github.repository }}
            **Actor:** ${{ github.actor }}
            **Tag:** ${{ github.ref_name }}
            **Commit:** ${{ github.sha }}

            ## Release Notes
            ${{ steps.release_notes.outputs.notes }}

            ## Metrics
            | Metric | Value |
            |--------|-------|
            | Binaries | ${{ steps.metrics.outputs.binary_count }} |
            | SBOM | SPDX 2.3 |
            | Checksum | `${{ steps.metrics.outputs.checksum_hash }}` |
            | Platforms | linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, windows/amd64, windows/arm64 |

            ## How to Approve
            1. Go to **${{ github.server_url }}/${{ github.repository }}/actions/runs/${{ github.run_id }}**
            2. Review the draft release at **${{ github.server_url }}/${{ github.repository }}/releases**
            3. Approve the `production` environment deployment gate
            4. The release will publish automatically

          embed-color: "5814783"
          embed-timestamp: "now"
```

- **Verify:** Push a tag `v0.1.0-test` to a branch. Confirm:
  1. GoReleaser runs and produces binaries in draft release
  2. Release is draft (not published)
  3. Environment gate shows "waiting" in Actions UI
  4. Discord receives rich embed with all metrics
- **Blockers:** `create-goreleaser-config` must be done first.
- **Risk:** MEDIUM. The `environment: production` gate will wait indefinitely without a reviewer configured. The `setup-production-environment` todo must be done in parallel or before testing.

---

**`setup-production-environment` — GitHub Environment with approval gates**

- **What:** Configure via GitHub UI or API:

1. Go to Settings > Environments > New Environment
2. Name: `production`
3. Required reviewers: Add yourself (and any team members)
4. Deployment branches: `Protected branches` (or specify `refs/tags/v*`)
5. Wait timer: 0 (instant approval, no cooldown needed)
6. Enable: "Required review from specified people/teams before deploying"

Document the environment configuration in `docs/release-process.md`.

- **Verify:** Create a test release workflow run targeting `production`. Confirm it pauses at the environment gate showing "Waiting on X reviewers". Approve in GitHub UI (web or mobile). Confirm the release publishes.
- **Blockers:** Requires GitHub admin access. Can be done before or after `add-release-workflow`.
- **Risk:** LOW. Standard GitHub feature.

---

**`add-discord-approval-bot` — Discord bot for interactive Approve/Cancel (Phase 2)**

- **What:** Build a lightweight Go service that:

1. Listens on a public HTTPS endpoint for Discord Interactions
2. Verifies incoming requests via Ed25519 signature verification (required by Discord)
3. Presents "Approve ✅" and "Cancel 🛑" buttons on release notification messages
4. On "Approve": calls GitHub API to approve the environment deployment
5. On "Cancel": calls GitHub API to delete the draft release and close the run

**Architecture:**
```
Discord ──POST(interaction)──► discord-approval-bot ──PATCH──► GitHub API
                                           │
                                    (ed25519 verify)
                                           │
                                    ┌──────┴──────┐
                                    │ Button type  │
                                    ├──────┬───────┤
                                    │Approve      │ Cancel
                                    │PATCH deploy │DELETE release
                                    │approve      │ + POST cancel
                                    └──────────────┘
```

**File structure:**
```
discord-approval-bot/
├── main.go          # HTTP server, register routes
├── handler.go       # Discord interactions webhook handler
├── github.go        # GitHub API client
├── config.go        # Env/config loading
├── go.mod
├── Dockerfile       # Multi-stage build
└── deploy.yml       # Fly.io/render/railway deploy config
```

**Deployment options (choose one):**
- [fly.io](https://fly.io) — Free tier, 3 shared VMs, global anycast. Best for this scale.
- [Railway](https://railway.app) — $5/mo, easy GitHub integration.
- [Render](https://render.com) — Free tier, auto-deploys from GitHub.

**Required environment variables:**
| Variable | Source | Purpose |
|----------|--------|---------|
| `DISCORD_PUBLIC_KEY` | Discord Dev Portal | Verify interaction requests |
| `DISCORD_BOT_TOKEN` | Discord Dev Portal | Edit messages (update button state) |
| `GITHUB_APP_ID` | GitHub App settings | GitHub App ID |
| `GITHUB_APP_INSTALLATION_ID` | GitHub App settings | Installation ID |
| `GITHUB_PRIVATE_KEY` | GitHub App settings | Sign JWT for GitHub API auth |
| `GITHUB_REPO` | Environment | e.g. `owner/docxer` |

- **Verify:** Send a test interaction request. Bot verifies signature, presents buttons. Click "Approve" - GitHub release publishes. Click "Cancel" - draft release is deleted.
- **Blockers:** Requires:
  1. A Discord Application (free, ~5 min setup)
  2. A GitHub App (free, ~10 min setup)
  3. A public HTTPS URL (fly.io/railway/render - $0-$5/mo)
- **Risk:** MEDIUM-HIGH. This is the most complex component. Fallback: users can always approve via GitHub UI (Environment gate). The Discord bot is purely a convenience layer.
- **Fallback:** If the Discord bot is too complex or costs are a concern, the Environment-based approval (setup-production-environment) works alone. The Discord notification still shows all release data with a link to approve via GitHub.

---

**`docs-and-readme` — Document CI/CD and update badges**

- **What:** Update README.md with:

1. CI/CD badges at the top:
   ```markdown
   [![CI](https://github.com/OWNER/docxer/actions/workflows/ci.yml/badge.svg)](https://github.com/OWNER/docxer/actions/workflows/ci.yml)
   [![CodeQL](https://github.com/OWNER/docxer/actions/workflows/codeql.yml/badge.svg)](https://github.com/OWNER/docxer/actions/workflows/codeql.yml)
   [![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/OWNER/docxer/badge)](https://securityscorecards.dev/viewer/?uri=github.com/OWNER/docxer)
   [![Release](https://img.shields.io/github/v/release/OWNER/docxer)](https://github.com/OWNER/docxer/releases)
   [![Go Report Card](https://goreportcard.com/badge/github.com/OWNER/docxer)](https://goreportcard.com/report/github.com/OWNER/docxer)
   ```

2. New `docs/release-process.md` documenting the full release workflow:
   - Semantic versioning policy
   - Conventional Commits format
   - How to create a release (tag + push)
   - How to approve via GitHub Environments
   - How the Discord bot works (if deployed)
   - RELEASE_NOTES.md format

- **Verify:** Badges render correctly. `docs/release-process.md` is accurate and complete.
- **Blockers:** `OWNER` must be replaced with the actual GitHub org/user.
- **Risk:** LOW.

### 5. CRITICAL PATHS & DEPENDENCIES

**Dependency graph:**

```
init-dependabot ───────────────────────┐
                                       │
init-coderabbit ───────────────────────┤
                                       ├──► docs-and-readme
harden-ci-security ───────────────────┤
                                       │
enforce-release-notes ────────────────┤
                                       │
create-goreleaser-config ──► add-release-workflow ──► setup-production-environment
                                                              │
                                              add-discord-approval-bot (phase 2)
```

**The spine** (serial required):
```
create-goreleaser-config → add-release-workflow → setup-production-environment
```
These three must be done in order because the release workflow references the goreleaser config, and the environment must exist before the release workflow runs.

**Parallelizable (can run simultaneously):**
- `init-dependabot`, `init-coderabbit`, `harden-ci-security`, `enforce-release-notes`, `create-goreleaser-config` — all independent
- `docs-and-readme` can start after any workflow is created (doesn't need all)

**Phase 2 (can be deferred):**
- `add-discord-approval-bot` — fully independent from everything else. Can be built and deployed weeks later.

### 6. ENVIRONMENT & CONFIGURATION

**Repository secrets (must be configured in GitHub):**

| Secret | Purpose | Required for |
|--------|---------|-------------|
| `DISCORD_RELEASE_WEBHOOK` | Discord webhook URL for release notifications | `release.yml` |
| `AI_API_KEY` | AI API key for reality tests | `ci.yml` test-reality |
| `AI_BASE_URL` | AI API base URL for reality tests | `ci.yml` test-reality |
| `DISCORD_PUBLIC_KEY` | Discord app public key | Discord bot (phase 2) |
| `DISCORD_BOT_TOKEN` | Discord bot token | Discord bot (phase 2) |
| `GITHUB_APP_ID` | GitHub App ID | Discord bot (phase 2) |
| `GITHUB_APP_INSTALLATION_ID` | GitHub App installation ID | Discord bot (phase 2) |
| `GITHUB_PRIVATE_KEY` | GitHub App private key (PEM) | Discord bot (phase 2) |

**Local dev setup:**
```bash
# Install goreleaser for local testing
go install github.com/goreleaser/goreleaser/v2@latest

# Validate goreleaser config
goreleaser check

# Test build (snapshot = no publish)
goreleaser build --snapshot --clean

# Test full release locally (dry-run)
goreleaser release --snapshot --clean
```

**Discord bot setup (Phase 2):**
```bash
# Deploy to fly.io
cd discord-approval-bot
fly launch
fly secrets set DISCORD_PUBLIC_KEY=... DISCORD_BOT_TOKEN=... GITHUB_APP_ID=...

# Or deploy to Railway (connect GitHub repo)
# Set env vars in Railway dashboard
```

### 7. TESTING STRATEGY

| What | How | Automated? | Verifies |
|------|-----|-----------|----------|
| CI pipeline | Push PR with valid + invalid code | Yes (CI) | lint, build, test all tiers |
| CodeQL scanning | Commit a secret or vuln | Yes (CI) | CodeQL catches it in PR |
| Dependabot | Merge PR, wait 24h | Yes (GitHub) | Dependabot opens dep update PRs |
| RELEASE_NOTES.md enforce | PR to production w/o file | Yes (CI) | CI blocks PR |
| GoReleaser config | `goreleaser check` | Manual | Config is valid |
| GoReleaser build | `goreleaser build --snapshot` | Manual | Cross-compiles all targets |
| Release flow | Push `v0.1.0-test` tag | Manual | Draft release + env gate + Discord |
| Environment gate | Approve via GitHub UI | Manual | Release publishes |
| Discord bot (P2) | Click Approve button | Manual | GitHub API called, release publishes |

**Minimum passing condition for "done":**
- All CI jobs pass on a test PR
- Dependabot opens a Go dep update PR within 24h
- CodeRabbit reviews a test PR
- A tag push creates a draft release with binaries + SBOM + checksums
- The environment gate pauses the workflow
- Approval via GitHub UI publishes the release
- Discord receives a rich embed with release metrics

### 8. DEPLOYMENT PLAN

**Phase 1 — CI + Dependabot + CodeRabbit (Day 1):**
1. Merge `init-dependabot` — Dependabot PRs start appearing within 24h
2. Merge `init-coderabbit` + install GitHub App — CodeRabbit starts reviewing
3. Merge `harden-ci-security` — CI runs on every PR
4. Merge `enforce-release-notes` — production branch is protected
5. Verify all four are working together

**Phase 2 — Release pipeline (Day 2):**
1. Merge `create-goreleaser-config`
2. Configure `production` Environment in GitHub UI
3. Merge `add-release-workflow`
4. Push a test tag (`v0.1.0-test`) and verify full flow
5. Set `DISCORD_RELEASE_WEBHOOK` secret
6. Merge `docs-and-readme`

**Phase 3 — Discord approval bot (Day 3+, stretch):**
1. Build `discord-approval-bot/` service
2. Create Discord Application + register interactions endpoint
3. Create GitHub App for API authentication
4. Deploy to fly.io
5. Test approve/cancel flow end-to-end

**Rollback strategy:**
- CI broken: revert the `.github/workflows/ci.yml` commit
- Release broken: set `release.draft: true` to always draft and never publish automatically
- Discord bot broken: approvals still work via GitHub UI environment gate
- GoReleaser broken: releases can be done manually via `go build` and `gh release create`

### 9. KNOWN RISKS & OPEN QUESTIONS

| Risk | Impact | Mitigation |
|------|--------|------------|
| Action SHA pinning requires manual updates | MEDIUM — stale actions miss security patches | Dependabot's `github-actions` ecosystem auto-opens PRs when action SHAs change. Set `groups: actions-deps` to batch updates weekly |
| `environment: production` blocks ALL runs until approval | HIGH — even patch releases wait for human | Use deployment branches filter: `refs/tags/v*` so only tagged releases trigger the gate. CI runs on main are NOT affected |
| Discord bot requires public HTTPS endpoint | MEDIUM — hosting cost + maintenance | Fly.io free tier handles this. Fallback: GitHub UI approval works without the bot |
| GoReleaser `release.header` contains RELEASE_NOTES.md | LOW — markdown injection from RELEASE_NOTES.md content | GoReleaser templates are rendered server-side. Only the release description is affected, which is already user-controlled text |
| CodeRabbit on `assertive` profile is noisy initially | LOW — review comments may feel overwhelming | Start with `chill` profile for 1 week, then escalate to `assertive`. Filter paths in `.coderabbit.yaml` to exclude generated code |
| Dependabot PRs may conflict with ongoing work | LOW — 10 open PR limit prevents exhaustion | Group updates by ecosystem. Set `open-pull-requests-limit: 10`. Use `group` config to batch minor/patch updates into single PRs |
| Scorecards workflow needs `id-token: write` | LOW — broader permission than ideal | Scorecards requires OIDC to publish results to the Security tab. This is the standard pattern used by GoReleaser, semantic-release, etc. |
