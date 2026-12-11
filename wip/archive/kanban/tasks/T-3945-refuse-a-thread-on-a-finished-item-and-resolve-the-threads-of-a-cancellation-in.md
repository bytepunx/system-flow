---
id: T-3945
type: task
nature: remediation
title: Refuse a thread on a finished item, and resolve the threads of a cancellation, in the threads package
status: done
parent: S-0929
owner: alex
created: 2026-12-11T01:06:30Z
updated: 2026-12-11T01:43:38Z
transitions:
  - to: ready
    at: 2026-12-11T01:06:50Z
    by: agent-S-0929
  - to: in-progress
    at: 2026-12-11T01:06:50Z
    by: agent-S-0929
  - to: done
    at: 2026-12-11T01:43:02Z
    by: agent-S-0929
stream: S-0929
tags: [flai]
touches: [flai/internal/threads/archived.go, flai/internal/threads/threads.go, design/components/flaiover/src/lib/components/CancelConfirm.examples.json, design/system/flaiover-dashboard.md, design/system/workflow.md, flai/cmd/accept_threads_test.go, flai/cmd/archive_test.go, flai/cmd/check_stats_test.go, flai/cmd/queue_test.go, flai/cmd/stats_test.go, flai/internal/harness/harness_test.go, flai/internal/mcpserver/orchestrate.go, flai/internal/mergequeue/eligible_test.go, flai/internal/serve/remind_test.go, flai/internal/threads/finished.go, flai/internal/threads/finished_test.go]
usage:
  source: log
  seconds: 2172
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2578
      output: 29764
      cache_read: 6286587
      cache_write: 235039
      cost: 3.7424
---
# T-3945 Refuse a thread on a finished item, and resolve the threads of a cancellation, in the threads package

## Work

In `flai/internal/threads`: `New` refuses an item that is done, cancelled, or archived, named by its ID or its file's path, and a plain reply no longer reopens a resolved thread there. `NewByFlai` opens flai's own thread on `system-flow.yaml` when its item is finished. `ResolveCancelled` resolves what a cancellation leaves open.

## Done when

The package's tests show each and pass.

## Notes

Waits for nothing.
