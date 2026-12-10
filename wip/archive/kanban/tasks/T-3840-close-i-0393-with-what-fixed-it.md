---
id: T-3840
type: task
nature: improvement
title: Close I-0393 with what fixed it
status: done
parent: S-0904
owner: alex
created: 2026-12-09T05:05:56Z
updated: 2026-12-10T01:25:21Z
transitions:
  - to: ready
    at: 2026-12-10T01:25:10Z
    by: agent-S-0904
  - to: in-progress
    at: 2026-12-10T01:25:11Z
    by: agent-S-0904
  - to: done
    at: 2026-12-10T01:25:21Z
    by: agent-S-0904
stream: S-0904
tags: [flai]
touches: [design/issues/I-0393-a-formula-input-s-value-is-substituted-raw-into-a-step-s-command-line-and-only.md]
after: [T-3837, T-3838]
usage:
  source: log
  seconds: 10
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 10
      output: 2914
      cache_read: 547129
      cache_write: 31473
      cost: 0.361
---
# T-3840 Close I-0393 with what fixed it

## Work

Close I-0393 with `flai issue close I-0393 --reason "<what fixed it>"`. The reason names the run-line fill and its refusal from T-3836, the tests from T-3836 and T-3837, and the ADR from T-3838. Do not edit the issue file by hand.

This task waits for T-3837 and T-3838: the reason cites the tests and the ADR they write.

## Done when

- I-0393 is closed, with a reason naming the fix, the tests, and the ADR.
- `design/issues/summary.md`, which flai regenerates, no longer lists I-0393 as open.
- Story criteria 1 and 2 are ticked with `flai criteria tick`.

## Notes

Drafted by the planner.
