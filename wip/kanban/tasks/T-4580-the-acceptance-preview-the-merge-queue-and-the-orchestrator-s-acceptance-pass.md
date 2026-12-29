---
id: T-4580
type: task
nature: remediation
title: The acceptance preview, the merge queue, and the orchestrator's acceptance pass over a waived criterion
status: done
parent: S-1070
owner: alex
created: 2026-12-28T23:33:34Z
updated: 2026-12-29T07:04:51Z
transitions:
  - to: ready
    at: 2026-12-29T06:39:31Z
    by: agent-S-1070
  - to: in-progress
    at: 2026-12-29T06:39:32Z
    by: agent-S-1070
  - to: done
    at: 2026-12-29T07:04:51Z
    by: agent-S-1070
stream: S-1070
tags: [cli]
touches: [flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/preview/accept_workflow_test.go, flai/internal/preview/orchestrator.go, flai/internal/preview/evidence_test.go, flai/internal/hostapi/writes_test.go]
after: [T-4578]
usage:
  source: log
  seconds: 1519
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 218
      output: 16226
      cache_read: 1863819
      cache_write: 212824
      cost: 1.9303
---
# T-4580 The acceptance preview, the merge queue, and the orchestrator's acceptance pass over a waived criterion

## Work

It waits for T-4578, whose function answers the criteria neither ticked nor waived. Each place below judges the boxes itself today, through `itemedit.Criteria`, which knows no waiver.

- `flai/internal/mergequeue/eligible.go`, `unticked`: the reason `criteria_unticked`, its numbers, and its **Tick** action name only a criterion neither ticked nor waived. The approval for the validating lane (`approvalGate`, `ApprovalOf`), the lane's landing, and the queue's batch all read this reason.
- `flai/internal/preview/accept.go`, `acceptRuleBlocker`: the case for `criteria-ticked`. The blocker keeps its words.
- `flai/internal/preview/orchestrator.go`: `criterion_unticked` leaves out a waived criterion, and so do `unevidenced` and `stepsUndoneIn`: the evidence needs no item for it. An item given for one anyway is not refused.

Tests:

- For each of the three: all ticked or waived passes; one waived and one not names only the second; a waiver whose criterion was reworded, and one that was ended, block again.
- Evidence with no item for a waived criterion passes, and evidence with no item for a ticked one is refused as now.
- The helper `story` in `eligible_test.go`, and the story in `writes_test.go` that waives `works`, use a waiver only to reach review and then expect `criteria_unticked`. Take the waiver out once the story is in review, so that they still test an unticked criterion.

## Done when

- The cases above are tested and pass.
- `grep` finds no acceptance path under `flai/internal` that reads a box's tick without its waiver, but for the pull request's body, which shows the boxes as the story has them.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1070.
