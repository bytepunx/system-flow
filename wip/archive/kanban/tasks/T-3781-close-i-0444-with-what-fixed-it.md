---
id: T-3781
type: task
nature: remediation
title: Close I-0444 with what fixed it
status: done
parent: S-0888
owner: alex
created: 2026-12-08T08:59:24Z
updated: 2026-12-08T09:58:55Z
transitions:
  - to: ready
    at: 2026-12-08T09:58:46Z
    by: agent-S-0888
  - to: in-progress
    at: 2026-12-08T09:58:46Z
    by: agent-S-0888
  - to: done
    at: 2026-12-08T09:58:55Z
    by: agent-S-0888
stream: S-0888
tags: [issues]
touches: [design/issues/I-0444-a-close-out-runs-its-slow-tiers-again-whole-each-time-main-moves-under-it-and-a.md, design/issues/summary.md]
after: [T-3778, T-3779]
usage:
  source: log
  seconds: 9
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 48
      output: 1647
      cache_read: 345612
      cache_write: 11955
      cost: 0.1747
---
# T-3781 Close I-0444 with what fixed it

## Work

It waits for T-3778 and T-3779, which build the fix. It can run beside the documentation task, since their paths differ.

Run `flai issue close I-0444 --reason "<reason>"`. The reason names the new ADR, what the sync step and main's new paths now leave out, which tiers a round runs again, and the test that reproduces S-0872's round 2. `flai issue close` writes the issue and `design/issues/summary.md`.

Tick the story's criteria with `flai criteria tick` once each is verified: the first with the test from T-3778 and, if built, T-3779; the second once the issue is closed.

## Done when

- I-0444 is closed with a reason that says what fixed it.
- `design/issues/summary.md` no longer lists it.
- Both of the story's criteria are ticked.

## Notes
