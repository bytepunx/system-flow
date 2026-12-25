---
id: T-4443
type: task
nature: improvement
title: A host API method back-fills agent usage for every story, detached, behind the host action S-1030 names
status: done
parent: S-1044
owner: alex
created: 2026-12-23T04:01:29Z
updated: 2026-12-25T00:17:35Z
transitions:
  - to: ready
    at: 2026-12-24T23:53:47Z
    by: agent-S-1044
  - to: in-progress
    at: 2026-12-24T23:53:47Z
    by: agent-S-1044
  - to: done
    at: 2026-12-25T00:17:34Z
    by: agent-S-1044
stream: S-1044
tags: [cli]
touches: [flai/internal/hostapi/usage.go, flai/internal/hostapi/usage_test.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts, flai/internal/hostapi/guardreads_test.go]
usage:
  source: log
  seconds: 1427
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 398
      output: 14304
      cache_read: 4520469
      cache_write: 168423
      cost: 2.2646
  strategic:
    - kind: orchestrator
      seconds: 11
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 5
          cache_read: 59731
          cache_write: 1222
          cost: 0.0229
---
# T-4443 A host API method back-fills agent usage for every story, detached, behind the host action S-1030 names

## Work

Criterion 1. It waits for nothing in this story; the story waits for S-1031's run record and S-1032.

- Add the spec in a new `usage.go`, merged in `writeMethods` (`flai/internal/hostapi/writes_methods.go`). Its `build` runs `flai serve agent usage --all --write` (`flai/cmd/serve_usage.go`). Give it a `detachTimeout`, as `checks.run` has, so the run continues past the request, and the run record S-1031 adds records its end.
- Add it to the contract test.

## Done when

- Tests in `usage_test.go` cover a run that records its start and end, and the host action off.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
