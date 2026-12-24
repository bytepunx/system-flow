---
id: T-4431
type: task
nature: improvement
title: A host API method sets the reminder channel and a read returns it, behind the host action S-1030 names
status: done
parent: S-1041
owner: alex
created: 2026-12-23T03:59:59Z
updated: 2026-12-24T22:31:56Z
transitions:
  - to: ready
    at: 2026-12-24T21:53:44Z
    by: agent-S-1041
  - to: in-progress
    at: 2026-12-24T21:53:44Z
    by: agent-S-1041
  - to: done
    at: 2026-12-24T22:31:55Z
    by: agent-S-1041
stream: S-1041
tags: [cli]
touches: [flai/internal/hostapi/notify.go, flai/internal/hostapi/notify_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/settings.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/guardreads_test.go, flai/cmd/serve_view.go, flai/cmd/serve_view_test.go, flaiover/src/lib/server/agent.ts]
usage:
  source: log
  seconds: 2291
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 564
      output: 34636
      cache_read: 7364718
      cache_write: 345990
      cost: 4.2374
---
# T-4431 A host API method sets the reminder channel and a read returns it, behind the host action S-1030 names

## Work

Criterion 1. It waits for nothing in this story; the story waits for S-1031 and S-1032.

- Add a write spec and a read spec (`reads: true`, as `resolve.status` is) in a new `notify.go`, merged in `writeMethods` (`flai/internal/hostapi/writes_methods.go`). The write's `build` runs `flai serve notify set` with the channel's fields, as `flai/cmd/serve_notify.go` takes them. The read returns the channel from the host config, leaving out any secret.
- Add the write to the contract test.

## Done when

- Tests in `notify_test.go` cover a set, a read after it, a field refused, and a refusal with the host action off.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
