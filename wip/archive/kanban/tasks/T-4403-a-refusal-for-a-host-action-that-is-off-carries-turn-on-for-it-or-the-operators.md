---
id: T-4403
type: task
nature: improvement
title: A refusal for a host action that is off carries Turn on for it, or the operators guide's reason for a shell-only one
status: done
parent: S-1035
owner: alex
created: 2026-12-23T03:54:23Z
updated: 2026-12-24T17:53:54Z
transitions:
  - to: ready
    at: 2026-12-24T17:16:45Z
    by: agent-S-1035
  - to: in-progress
    at: 2026-12-24T17:16:45Z
    by: agent-S-1035
  - to: done
    at: 2026-12-24T17:53:54Z
    by: agent-S-1035
stream: S-1035
tags: [cli]
touches: [flai/internal/hostapi/writes_outcome.go, flai/internal/hostapi/writes_outcome_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_test.go]
after: [T-4496]
usage:
  source: log
  seconds: 2229
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 236
      output: 17511
      cache_read: 3651154
      cache_write: 150262
      cost: 1.9879
---
# T-4403 A refusal for a host action that is off carries Turn on for it, or the operators guide's reason for a shell-only one

## Work

Criterion 1. It waits for nothing in this story; the story waits for S-1031's action type.

- `notEnabled` (`flai/internal/hostapi/writes_outcome.go`, about lines 37–41) returns `{action, enable}` in `Data`. Add the actions the ADR decides: `settings.action` for the host action. Keep `enable` for older dashboards.
- The host-wide variant (`writes_methods.go`, about lines 247–253) does the same, with its `hostwide` flag.
- For `settings`, `auto-approve`, and `auto-upgrade`, carry no action; carry the reason the operators guide gives.

## Done when

- Tests in `writes_outcome_test.go` and `writes_test.go` cover a project host action, a host-wide one, and a shell-only one.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
