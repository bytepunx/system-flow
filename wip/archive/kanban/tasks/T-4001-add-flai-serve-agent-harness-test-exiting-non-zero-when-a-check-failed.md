---
id: T-4001
type: task
nature: feature
title: Add flai serve agent harness test, exiting non-zero when a check failed
status: done
parent: S-0946
owner: alex
created: 2026-12-11T19:13:19Z
updated: 2026-12-12T08:12:27Z
transitions:
  - to: ready
    at: 2026-12-12T07:53:41Z
    by: agent-S-0946
  - to: in-progress
    at: 2026-12-12T07:53:42Z
    by: agent-S-0946
  - to: done
    at: 2026-12-12T08:12:27Z
    by: agent-S-0946
stream: S-0946
tags: [cli]
touches: [flai/cmd/serve_harness.go, docs/users/flai-reference.md, docs/operators/settings.md, flai/cmd/serve_harness_test.go]
after: [T-4000]
usage:
  source: log
  seconds: 1125
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 51
      output: 18844
      cache_read: 3378119
      cache_write: 171620
      cost: 2.1015
---
# T-4001 Add flai serve agent harness test, exiting non-zero when a check failed

## Work

Add `flai serve agent harness test <name>` to `flai/cmd/serve_harness.go`, for the project it runs in, printing each check of T-4000's probe with its outcome and fix, `--json` giving the same, and exiting non-zero when any check failed. Waits for T-4000, whose probe it runs.

## Done when

`serve_actions_test.go` covers a passing harness, a failing one, and an unknown name, and `flai test` passes on `flai/cmd`.

## Notes
