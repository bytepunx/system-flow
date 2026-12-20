---
id: T-4347
type: task
nature: remediation
title: The channel design says the channel removes project before dispatch, and I-0507 is closed
status: done
parent: S-1023
owner: alex
created: 2026-12-20T12:15:49Z
updated: 2026-12-20T13:10:22Z
transitions:
  - to: ready
    at: 2026-12-20T13:10:10Z
    by: agent-S-1023
  - to: in-progress
    at: 2026-12-20T13:10:10Z
    by: agent-S-1023
  - to: done
    at: 2026-12-20T13:10:22Z
    by: agent-S-1023
stream: S-1023
tags: [design, issues]
touches: [design/system/dashboard-host-channel.md]
after: [T-4345, T-4346]
usage:
  source: log
  seconds: 12
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 8
      output: 1738
      cache_read: 525910
      cache_write: 30264
      cost: 0.3408
  strategic:
    - kind: orchestrator
      seconds: 9
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 8
          cache_read: 24930
          cache_write: 572
          cost: 0.0094
---
# T-4347 The channel design says the channel removes project before dispatch, and I-0507 is closed

## Work

- In `design/system/dashboard-host-channel.md`, item 19 of `## Decision` says flai checks `project` against the key it serves. Add that the channel then removes it from the params before the method reads them, so a method that refuses unknown fields, as the `upgrade.*` methods and `settings.harness_test` do, never sees it (I-0507). Bump the front matter's `updated`.
- Close the issue with `flai issue close I-0507 --reason "<what fixed it>"`, naming the channel change and the test that reproduces the dashboard's call.

Waits for T-4345, whose change the text describes, and T-4346, whose test the close reason names.

## Done when

- `design/system/dashboard-host-channel.md` says the channel removes `project` before dispatch.
- I-0507 is closed with a reason naming the fix and its test.
- `flai test design/system/dashboard-host-channel.md` passes.

## Notes
