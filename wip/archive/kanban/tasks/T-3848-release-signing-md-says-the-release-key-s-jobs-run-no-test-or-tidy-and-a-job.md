---
id: T-3848
type: task
nature: remediation
title: release-signing.md says the release key's jobs run no test or tidy, and a job without the key checks the tagged tree
status: done
parent: S-0909
owner: alex
created: 2026-12-09T05:06:32Z
updated: 2026-12-09T20:59:08Z
transitions:
  - to: ready
    at: 2026-12-09T20:57:43Z
    by: agent-S-0909
  - to: in-progress
    at: 2026-12-09T20:57:43Z
    by: agent-S-0909
  - to: done
    at: 2026-12-09T20:59:08Z
    by: agent-S-0909
stream: S-0909
tags: [release, docs]
touches: [design/system/release-signing.md]
after: [T-3843]
usage:
  source: log
  seconds: 85
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 20
      output: 5029
      cache_read: 2214607
      cache_write: 58525
      cost: 1.0118
  strategic:
    - kind: orchestrator
      seconds: 18
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 5
          output: 46
          cache_read: 224177
          cache_write: 34016
          cost: 0.0869
        - model: claude-sonnet-5-5
          input: 3
          output: 24
          cache_read: 25049
          cache_write: 11331
          cost: 0.0304
---
# T-3848 release-signing.md says the release key's jobs run no test or tidy, and a job without the key checks the tagged tree

## Work

Second layer: it waits for T-3843, whose workflow it describes. It runs beside T-3845, which shares no path with it.

In `design/system/release-signing.md`, in present tense and naming no story still to come:

- In the bullets that describe `release-flai.yml` and `flai/.goreleaser.yaml`, say that the configuration has no `before` hooks. Say that the workflow's `verify` job, outside the environment `release`, runs `go mod tidy -diff` and the Go tests on the tagged tree before the `goreleaser` job builds and signs it.
- In [Keys](../../../design/system/release-signing.md#keys), where it says only the job that signs runs in the environment, add that this job runs no test and no `go mod tidy`. So no test and no dependency's `init` runs with the release key readable, and the signed binary is built from the tagged tree as it is (I-0418).

When another line under `design/` or `docs/` says the release build runs the tests, change it too, and widen this task's touches with `flai touches`.

## Done when

- `release-signing.md` states both points.
- `flai test design/system/release-signing.md` passes the markdown lint.

## Notes
