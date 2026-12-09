---
id: T-3861
type: task
nature: improvement
title: Add a CI workflow that runs govulncheck on flai and pnpm audit on flaiover
status: done
parent: S-0905
owner: alex
created: 2026-12-09T05:06:53Z
updated: 2026-12-09T20:47:17Z
transitions:
  - to: ready
    at: 2026-12-09T20:41:24Z
    by: agent-S-0905
  - to: in-progress
    at: 2026-12-09T20:41:39Z
    by: agent-S-0905
  - to: done
    at: 2026-12-09T20:47:17Z
    by: agent-S-0905
stream: S-0905
tags: [ci, supply-chain]
touches: [".github/workflows/vulnerability-scan.yml", design/tech/ci.md]
usage:
  source: log
  seconds: 338
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 27
      output: 12142
      cache_read: 1547174
      cache_write: 61256
      cost: 0.9532
---
# T-3861 Add a CI workflow that runs govulncheck on flai and pnpm audit on flaiover

## Work

No workflow under `.github/workflows/` runs `govulncheck`, `pnpm audit`, `gosec`, or an OSV scan (I-0394).

- Run `govulncheck ./...` in `flai/` and `pnpm audit --prod` in `flaiover/` locally first. A reachable finding a module's patch bump fixes is fixed here, with `flai/go.mod` and `flai/go.sum` added to the task's and the story's touches; one that needs a Go upgrade or a major bump is asked on a thread on the story, not built here.
- Write `.github/workflows/vulnerability-scan.yml`: a `govulncheck` job in `flai/`, Go from `flai/go.mod` through `actions/setup-go`, the tool at a pinned version through `go run golang.org/x/vuln/cmd/govulncheck@<version>`, which the Go checksum database verifies; and a `pnpm audit` job in `flaiover/`, pnpm and Node set up as `flaiover.yml` sets them, failing at the audit level the agent records in the narrative's `## Decisions`. Triggers: a pull request that changes `flai/go.mod`, `flai/go.sum`, `flaiover/pnpm-lock.yaml`, or the workflow, a push to main, a weekly schedule, and `workflow_dispatch`. Every `uses:` by commit SHA with its version in a comment, and `permissions: contents: read` at the top, so `scripts/ci-pins.sh` passes.
- Add the workflow to `design/tech/ci.md`'s workflow table, and `govulncheck` with its version to its component table.

Waits for nothing: it is in the first layer, beside the lockfile task, whose paths it does not touch.

## Done when

- `.github/workflows/vulnerability-scan.yml` runs `govulncheck` on `flai/` and `pnpm audit` on `flaiover/`, and `scripts/ci-pins.sh` passes on the repository.
- Both scans pass locally on the branch, or each finding left is recorded on a thread on the story.
- `design/tech/ci.md` lists the workflow and the tool.

## Notes
