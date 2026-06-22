# Release Process

## Overview

Docxer uses [GoReleaser](https://goreleaser.com) for automated releases triggered by git tags. Every release is:

1. **Drafted** automatically by CI when a tag is pushed
2. **Gated** by a GitHub Environment with required reviewers
3. **Published** only after human approval

## Semantic Versioning

Docxer follows [SemVer 2.0](https://semver.org):

- `vMAJOR.MINOR.PATCH` — e.g., `v1.2.3`
- Pre-release: `v1.2.3-alpha.1`, `v1.2.3-rc.1`

## Conventional Commits

All commits must follow [Conventional Commits](https://www.conventionalcommits.org/):

```
feat: add AI-powered search to MCP server
fix: correct tokenizer panic on empty input
perf: optimize TF-IDF precomputation
docs: update quickstart guide
test: add searcher edge case tests
chore: bump golangci-lint to v2.0
refactor: extract config types to core/types
build: update go dependencies
ci: pin GitHub Actions by commit SHA
```

The changelog is auto-generated from commit messages. Features, fixes, and performance improvements are grouped in the release notes; docs, tests, chores, and CI are excluded.

## Creating a Release

### Prerequisites

- `RELEASE_NOTES.md` at the repo root with a human-readable summary of changes
- All CI checks pass on the target commit
- You have write access to the repository

### Steps

```bash
# 1. Create RELEASE_NOTES.md
cat > RELEASE_NOTES.md << 'EOF'
## What's Changed

- New feature: AI-powered documentation search
- Performance: 3x faster TF-IDF indexing with precomputed norms
- Fix: MCP server handles empty search results gracefully

**Full Changelog:** https://github.com/abdou-da0wew/docxer/compare/v0.2.0...v0.3.0
EOF

# 2. Commit and push
git add RELEASE_NOTES.md
git commit -m "docs: release notes for v0.3.0"
git push

# 3. Tag and push
git tag -a v0.3.0 -m "v0.3.0: AI-powered search and performance improvements"
git push origin v0.3.0
```

### What Happens Next

1. The `Release` workflow triggers on the tag push
2. GoReleaser builds binaries for 6 platforms (linux + darwin + windows × amd64 + arm64)
3. A draft GitHub Release is created with:
   - Cross-compiled binaries (tar.gz / zip)
   - SHA256 checksums (`checksums.txt`)
   - SPDX SBOM (`docxer_v0.3.0.spdx.json`)
   - Auto-generated changelog
4. A Discord notification is sent (if `DISCORD_RELEASE_WEBHOOK` is configured)
5. The workflow pauses at the `production` environment gate

### Approving a Release

**Via GitHub UI (recommended):**

1. Go to the [Actions tab](https://github.com/abdou-da0wew/docxer/actions)
2. Click the workflow run for the release tag
3. Click "Review deployments"
4. Select the `production` environment
5. Click "Approve and deploy"

**Via Discord (if the approval bot is deployed):**

1. Click "Approve" on the Discord release notification
2. The bot calls the GitHub API to approve the deployment
3. The release publishes automatically

After approval, the draft release is published and available at:
`https://github.com/abdou-da0wew/docxer/releases`

### Canceling a Release

If a release should not proceed:

1. Go to the Actions workflow run
2. Click "Review deployments"
3. Select "Reject"

Or (Discord bot):
1. Click "Cancel" on the Discord notification
2. The bot deletes the draft release and cancels the workflow

## RELEASE_NOTES.md Format

```markdown
## What's Changed
- Brief list of changes that users and operators care about
- Not a changelog dump — highlight breaking changes, new features, and fixes

### Breaking Changes
- List any breaking changes and migration steps

### New Features
- Feature descriptions with usage examples

### Bug Fixes
- Fix descriptions with issue numbers if applicable

### Performance
- Performance improvements with metrics if applicable

**Full Changelog:** https://github.com/abdou-da0wew/docxer/compare/vPREVIOUS...vCURRENT
```

## Rollback

If a release has a critical bug:

```bash
# Option 1: Revert the commit and tag a new patch version
git revert <commit-sha>
git commit -m "fix: revert broken change from v0.3.0"
git push
git tag -a v0.3.1 -m "v0.3.1: revert broken change"
git push origin v0.3.1

# Option 2: Delete the release and tag (only if no one has pulled it)
gh release delete v0.3.0
git push --delete origin v0.3.0
```

## Local Testing

```bash
# Install goreleaser
go install github.com/goreleaser/goreleaser/v2@latest

# Validate configuration
goreleaser check

# Test build without publishing
goreleaser build --snapshot --clean

# Test full release locally
goreleaser release --snapshot --clean
```

## Environment Variables

| Variable | Required | Purpose |
|----------|----------|---------|
| `DISCORD_RELEASE_WEBHOOK` | No | Discord webhook URL for release notifications |
| `AI_API_KEY` | No | AI API key for reality tests |
| `AI_BASE_URL` | No | AI API base URL for reality tests |
| `DISCORD_PUBLIC_KEY` | No (Discord bot) | Discord app public key |
| `DISCORD_BOT_TOKEN` | No (Discord bot) | Discord bot token |
| `GITHUB_APP_ID` | No (Discord bot) | GitHub App ID |
| `GITHUB_APP_INSTALLATION_ID` | No (Discord bot) | GitHub App installation ID |
| `GITHUB_PRIVATE_KEY` | No (Discord bot) | GitHub App private key |

## Production Environment

The `production` GitHub Environment enforces:
- **Deployment branch policy**: Only protected branches can deploy
- **Required reviewers** (optional): Add team members via Settings > Environments > production
