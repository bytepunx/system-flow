---
id: T-3691
type: task
nature: remediation
title: Close I-0437 with the reason naming the fix
status: done
parent: S-0865
owner: alex
created: 2026-12-02T19:29:05Z
updated: 2026-12-02T20:20:05Z
transitions:
  - to: ready
    at: 2026-12-02T20:10:54Z
    by: system-flow
  - to: in-progress
    at: 2026-12-02T20:10:54Z
    by: system-flow
  - to: done
    at: 2026-12-02T20:20:05Z
    by: agent-S-0865
stream: S-0865
tags: [issues]
touches: [design/issues/I-0437-flai-stream-sync-reports-a-rebased-branch-undoes-main-s-line-when-both-extend.md, design/issues/summary.md]
after: [T-3689]
usage:
  source: log
  seconds: 551
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 11
      output: 2429
      cache_read: 989760
      cache_write: 36109
      cost: 0.4645
  strategic:
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 7
          cache_read: 39968
          cache_write: 1010
          cost: 0.0133
---
# T-3691 Close I-0437 with the reason naming the fix

## Work

Close the issue once the fix is in. It waits for T-3689, the fix the reason names. It runs beside the ADR task, with no path in common.

- Run `flai issue close I-0437 --reason "<reason>"`, the reason naming T-3689's rule for a one-line YAML or JSON list and the tests T-3688 wrote. `design/issues/summary.md` is written again by it.

## Done when

- I-0437 is closed with that reason, and `design/issues/summary.md` lists it closed.

## Notes
