---
id: T-3766
type: task
nature: remediation
title: Close I-0441 with the reason naming the opener's mark and the widened orchestrator rule
status: done
parent: S-0893
owner: alex
created: 2026-12-08T08:57:56Z
updated: 2026-12-08T11:34:09Z
transitions:
  - to: ready
    at: 2026-12-08T11:33:58Z
    by: agent-S-0893
  - to: in-progress
    at: 2026-12-08T11:33:58Z
    by: agent-S-0893
  - to: done
    at: 2026-12-08T11:34:09Z
    by: agent-S-0893
stream: S-0893
tags: [flai]
touches: [design/issues/I-0441-flai-serve-confirms-after-confirm-after-a-recommendation-whose-action-only-the.md, design/issues/summary.md]
after: [T-3761, T-3762, T-3763, T-3764, T-3765]
usage:
  source: log
  seconds: 11
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 15
      output: 3486
      cache_read: 921675
      cache_write: 39249
      cost: 0.498
---
# T-3766 Close I-0441 with the reason naming the opener's mark and the widened orchestrator rule

## Work

This task closes the issue the story remediates, criterion 2. It waits for T-3763 and T-3765, the last tasks of the two parts of the fix, so that the reason names what is on the branch.

Run `flai issue close I-0441 --reason "<reason>"`. The reason names the ADR from T-3761, the opener's mark that flai serve's confirmer now passes over (T-3762, T-3764), and the orchestrator's widened operator-alone rule (T-3763). It also names the test that reproduces TH-1349 in `flai/internal/serve/confirm_test.go`.

## Done when

- I-0441's status is closed, with that reason, and `design/issues/summary.md` lists it so.
- `flai check --strict` passes.

## Notes
