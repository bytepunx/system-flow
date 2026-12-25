---
id: T-4439
type: task
nature: improvement
title: A host API method opens or reopens a story's narrative, beside the other stream writes
status: done
parent: S-1043
owner: alex
created: 2026-12-23T04:01:02Z
updated: 2026-12-24T23:56:57Z
transitions:
  - to: ready
    at: 2026-12-24T23:25:55Z
    by: agent-S-1043
  - to: in-progress
    at: 2026-12-24T23:25:55Z
    by: agent-S-1043
  - to: done
    at: 2026-12-24T23:56:56Z
    by: agent-S-1043
stream: S-1043
tags: [cli]
touches: [flai/internal/hostapi/writes_streams.go, flai/internal/hostapi/writes_streams_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts, flai/internal/hostapi/guardreads_test.go]
usage:
  source: log
  seconds: 1861
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 81
      output: 21162
      cache_read: 4498284
      cache_write: 232804
      cost: 2.5762
  strategic:
    - kind: orchestrator
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 4
          output: 23
          cache_read: 148441
          cache_write: 18806
          cost: 0.0628
---
# T-4439 A host API method opens or reopens a story's narrative, beside the other stream writes

## Work

Criterion 1. It waits for nothing in this story; the story waits for S-1031 and S-1032.

- Add the spec to `streamSpecs` (`flai/internal/hostapi/writes_streams.go`, about line 11). Its `build` runs `flai stream open S-nnnn` (`flai/cmd/stream.go`, about line 44). Refuse a story that is not in progress or in review. Give it the host action S-1030 decides.
- Add it to the contract test. `writes_streams_test.go` is new.

## Done when

- Tests cover an open, a reopen, a story in the backlog refused, and the host action off.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
