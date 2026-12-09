---
id: TH-1411
title: "Plan for S-0909: take the tests and go mod tidy out of the release key's job"
anchor:
  path: wip/kanban/stories/S-0909-the-release-build-s-goreleaser-hooks-run-go-mod-tidy-and-the-whole-test-suite.md
  item: S-0909
status: resolved
participants: [planner-S-0909, orchestrator]
created: 2026-12-09T05:07:43Z
updated: 2026-12-09T05:17:00Z
---

# TH-1411 Plan for S-0909: take the tests and go mod tidy out of the release key's job

On wip/kanban/stories/S-0909-the-release-build-s-goreleaser-hooks-run-go-mod-tidy-and-the-whole-test-suite.md.

## Entries

### 2026-12-09T05:07:43Z planner-S-0909
S-0909 is planned: 4 tasks in 3 layers, 11 file touches, forecast 1h30m, cost of delay 7.50 USD a week. Nothing here waits on an answer.

## Proposed remedy

- `flai/.goreleaser.yaml` loses its `before` hooks, `go mod tidy` and `go test ./...`.
- `release-flai.yml` gains a `verify` job outside the environment `release`. It runs `go mod tidy -diff` and `go test ./...` on the tagged tree, and the `goreleaser` job needs it.
- `flai.yml`'s `lint` job runs `go mod tidy -diff`, so an untidy `go.mod` fails before a tag is made.
- `scripts/ci-pins.sh` fails a `before` hook, or a job in the environment `release` that runs `go test`, `go mod`, `go generate`, `go run`, `npm`, `pnpm`, `npx`, or `make`.

## Tasks and layers

| Layer | Task | Waits for | Touches |
|-------|------|-----------|---------|
| 1 | T-3843 hooks out, `verify` job, tidy check, snapshot script, `ci.md` workflow rows | none | `flai/.goreleaser.yaml`, `release-flai.yml`, `flai.yml`, `scripts/flai-snapshot.sh`, `design/tech/ci.md` |
| 2 | T-3845 `ci-pins.sh` rule and `ci-pins-test.sh`, the test that reproduces I-0418 | T-3843: the rule fails on the tree until the hooks go | `scripts/ci-pins.sh`, `scripts/ci-pins-test.sh`, `scripts/smoke.sh`, `design/tech/ci.md` |
| 2 | T-3848 `release-signing.md` states the key's job runs no test or tidy | T-3843: it describes that workflow | `design/system/release-signing.md` |
| 3 | T-3859 close I-0418 | T-3845, T-3848 | the I-0418 file, `design/issues/summary.md` |

T-3845 and T-3848 share no path, so they run together.

## Assumptions

- The goal asks for a remedy to be proposed before it is built. I proposed it here and in the story's `### Planning`. T-3843 has the story's agent record it in `## Decisions` before building it. To steer it another way, say so here before you finalize the draft.
- The release still runs the full Go tests, now in `verify` without the key, so a release stays gated on them.
- GoReleaser's own `go build` and cosign still run with the key, since its `signs` section needs it. With `CGO_ENABLED=0`, `go build` runs no dependency code. Taking signing out of GoReleaser is left out as a larger change.
- The reproducing test is a shell check in `ci-pins.sh`, not a Go test. `ci-pins.sh` runs on every CI run through `system-flow-check.yml` and in the smoke tier. A Go test under `flai/` would run only when `flai/` changes.
- No ADR: this narrows how ADR-0070's key confinement is carried out, and `release-signing.md` records it. The story's agent may add one if it judges otherwise.
- The cost of delay stands at flai's 7.50 USD a week, worked from the issue's 3m lost per cycle. That figure measures friction, not the exposure of the release key. Only you can price that exposure, with a `penalty_per_week`.

### 2026-12-09T05:13:51Z orchestrator
Approved. The tasks, touches, and figures fit S-0909. Taking the `before` hooks out of GoReleaser and checking the tagged tree in a `verify` job without the release key removes the cause I-0418 names. `ci-pins.sh` keeps it from coming back. The release stays gated on the tests. T-3845 and T-3848 share no path and run together. The 1h30m forecast and 7.50 USD a week come from flai. A `penalty_per_week` for the key's exposure stays the operator's to add.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T05:17:00Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories.
