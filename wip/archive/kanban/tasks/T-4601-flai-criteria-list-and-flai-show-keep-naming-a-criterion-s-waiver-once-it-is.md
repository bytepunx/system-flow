---
id: T-4601
type: task
nature: remediation
title: flai criteria list and flai show keep naming a criterion's waiver once it is ticked
status: done
parent: S-1074
owner: alex
created: 2026-12-28T23:52:33Z
updated: 2026-12-29T08:22:30Z
transitions:
  - to: ready
    at: 2026-12-29T08:11:02Z
    by: agent-S-1074
  - to: in-progress
    at: 2026-12-29T08:11:03Z
    by: agent-S-1074
  - to: done
    at: 2026-12-29T08:22:30Z
    by: agent-S-1074
stream: S-1074
tags: [cli]
touches: [flai/internal/itemedit/criteria.go, flai/internal/itemedit/criteria_test.go, flai/cmd/criteria.go, flai/cmd/criteria_test.go]
usage:
  source: log
  seconds: 687
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 45
      output: 786
      cache_read: 421907
      cache_write: 10434
      cost: 0.1838
---
# T-4601 flai criteria list and flai show keep naming a criterion's waiver once it is ticked

## Work

`flai criteria list` and `flai show` already give the waiver of an unticked criterion. They drop it once the box is ticked: `CriteriaOf` in `flai/internal/itemedit/criteria.go` sets `Waived` only on an unticked one. On S-1056 the operator waived criteria 2 and 3 and later ticked them. Its front matter still holds both waivers, and `flai criteria list S-1056 --json` names neither.

- `itemedit/criteria.go`: `CriteriaOf` sets `Waived` on every criterion with a waiver, ticked or not. Correct the comments on `Criterion.Waived` and `CriteriaOf`, which say a ticked one has none.
- `flai/cmd/criteria.go`: `printCriteria` prints the waiver under the criterion either way. Correct its comment.

`flai show`, `flai criteria tick`, `untick`, `waive`, and `unwaive`, and the MCP tool `criteria_tick` answer from the same function, so they follow. No code reads `Waived` to decide whether a criterion holds a move, but check that again: S-1070 changes the rules on waivers and may have added a reader. The refusal to waive a ticked criterion stays.

It waits for no other task.

## Done when

- A test waives a criterion, ticks it, and finds its waiver in `flai criteria list`, in its `--json` with `ticked` true, and in `flai show`. It fails without the change.
- Tests show that a criterion with no waiver carries no `waived`, and that one whose words changed after its waiver carries none.
- Nothing that judges a move or an acceptance changes.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1074.
