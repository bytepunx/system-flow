---
id: T-4545
type: task
nature: remediation
title: This board, the template's board, and the baseline flai carries name the thread rule on the move to review
status: cancelled
parent: S-1067
owner: alex
created: 2026-12-24T17:24:36Z
updated: 2026-12-29T22:21:33Z
transitions:
  - to: cancelled
    at: 2026-12-29T22:21:33Z
    by: agent-S-1067
stream: S-1067
tags: [cli, template]
touches: [design/workflows/board.md, template/root/design/workflows/board.md, flai/internal/workflow/baseline/board.md, flai/internal/workflow/baseline_test.go, template/CHANGELOG.md]
after: [T-4541, T-4573]
---
# T-4545 This board, the template's board, and the baseline flai carries name the thread rule on the move to review

## Work

Criterion 1, the workflow files. It waits for T-4541, whose rule these files name, and for T-4573, which changes `template/CHANGELOG.md` too.

If T-4570's ADR widens `no-open-question`, no board changes, since each names that rule already. Then cancel this task, move its test of the baseline to T-4541, and say so in the narrative's Decisions. Otherwise:

- Add T-4541's rule to the in-progress to review transition in `template/root/design/workflows/board.md` and the baseline `flai/internal/workflow/baseline/board.md`.
- Add it to this repository's `design/workflows/board.md` only as T-4570's ADR says, since an older flai refuses to open a project whose board names a rule it does not know (I-0518).
- Leave this board's missing `rebased` rule alone.
- Add a line to `template/CHANGELOG.md` for the template's board.

## Done when

- `flai check --strict` passes on each workflow file. `baseline_test.go` covers the rule on the baseline's move to review.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045. Its words changed by planner-S-1067, as TH-1673 approved.
- 2026-12-29T22:21:33Z: moved to cancelled: ADR-0410 widens no-open-question, which all three boards name already, so no board changes; its baseline test moves to T-4541
