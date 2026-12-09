---
id: T-3845
type: task
nature: remediation
title: scripts/ci-pins.sh fails a GoReleaser before hook and a release-environment job that runs the tree's tests or tooling
status: backlog
parent: S-0909
owner: alex
created: 2026-12-09T05:06:26Z
updated: 2026-12-09T05:06:39Z
transitions: []
stream: S-0909
tags: [ci, release, scripts]
touches: [scripts/ci-pins.sh, scripts/ci-pins-test.sh, scripts/smoke.sh, design/tech/ci.md]
after: [T-3843]
---
# T-3845 scripts/ci-pins.sh fails a GoReleaser before hook and a release-environment job that runs the tree's tests or tooling

## Work

Second layer: it waits for T-3843, since the new rule fails on the repository until T-3843 removes the hooks. It runs beside T-3848, which shares no path with it. It edits the `ci-pins.sh` line of `design/tech/ci.md` after T-3843 edited that file's workflow rows.

This is the test that reproduces I-0418. `scripts/ci-pins.sh` runs in every CI run through `system-flow-check.yml` and in the close-out's smoke tier.

- In `scripts/ci-pins.sh`, add two findings and list them in its header comment:
  - `flai/.goreleaser.yaml` with a top-level `before:` key.
  - A job in `.github/workflows/*.yml` that names `environment: release` and has a `run:` that runs `go test`, `go mod`, `go generate`, `go run`, `npm`, `pnpm`, `npx`, or `make`.
- Add `scripts/ci-pins-test.sh`. It builds temporary roots with the files `ci-pins.sh` reads. The root with I-0418's shape (`before:` hooks, and a release-environment job that runs `go mod tidy`) must give both findings and exit 1. The clean root must exit 0.
- In `scripts/smoke.sh`, run `ci-pins-test.sh` after `ci-pins.sh`, with an `echo` line naming I-0418.
- In `design/tech/ci.md`, add the new rule to the `scripts/ci-pins.sh` line.

## Done when

- `scripts/ci-pins-test.sh` exits 0, and its I-0418 root gives both findings.
- `scripts/ci-pins.sh` passes on the repository.
- `flai test` passes on the changed scripts, ShellCheck included.

## Notes
