---
id: T-4001
type: task
nature: feature
title: Add flai serve agent harness test, exiting non-zero when a check failed
status: backlog
parent: S-0946
owner: alex
created: 2026-12-11T19:13:19Z
updated: 2026-12-11T19:13:19Z
transitions: []
stream: S-0946
tags: [cli]
touches: [flai/cmd/serve_harness.go, flai/cmd/serve_actions_test.go]
after: [T-4000]
---
# T-4001 Add flai serve agent harness test, exiting non-zero when a check failed

## Work

Add `flai serve agent harness test <name>` to `flai/cmd/serve_harness.go`, for the project it runs in, printing each check of T-4000's probe with its outcome and fix, `--json` giving the same, and exiting non-zero when any check failed. Waits for T-4000, whose probe it runs.

## Done when

`serve_actions_test.go` covers a passing harness, a failing one, and an unknown name, and `flai test` passes on `flai/cmd`.

## Notes
