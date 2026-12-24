---
id: T-4545
type: task
nature: remediation
title: This board, the template's board, and the baseline flai carries name the thread rule on the move to review
status: backlog
parent: S-1067
owner: alex
created: 2026-12-24T17:24:36Z
updated: 2026-12-24T17:24:36Z
transitions: []
stream: S-1067
tags: [cli, template]
touches: [design/workflows/board.md, template/root/design/workflows/board.md, flai/internal/workflow/baseline/board.md, flai/internal/workflow/baseline_test.go, template/CHANGELOG.md]
after: [T-4541]
---
# T-4545 This board, the template's board, and the baseline flai carries name the thread rule on the move to review

## Work

Criterion 1, the workflow files. It waits for T-4541, whose rule these files name. Layer 1 also lands T-4542's resolve of flai's own send-back thread at the move, so the rule holds no send-back story once it is on.

- Add T-4541's rule to the in-progress to review transition in `design/workflows/board.md`, `template/root/design/workflows/board.md`, and the baseline `flai/internal/workflow/baseline/board.md`. If T-4541 widened `no-open-question` instead, change nothing here but the baseline test.
- Leave this board's missing `rebased` rule alone. The plan thread names it.
- Add a line to `template/CHANGELOG.md` for the template's board.

## Done when

- `flai check --strict` passes on each workflow file. `baseline_test.go` covers the rule on the baseline's move to review.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
