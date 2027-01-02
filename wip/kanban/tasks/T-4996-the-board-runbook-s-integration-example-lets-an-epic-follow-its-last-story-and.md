---
id: T-4996
type: task
nature: remediation
title: The board runbook's integration example lets an epic follow its last story, and the runbook and the design say why
status: backlog
parent: S-1153
owner: alex
created: 2027-01-02T10:57:02Z
updated: 2027-01-02T10:57:02Z
transitions: []
stream: S-1153
tags: [docs]
touches: [docs/operators/runbooks/change-the-board.md, design/system/workflow.md]
---
# T-4996 The board runbook's integration example lets an epic follow its last story, and the runbook and the design say why

## Work

The runbook's whole example under "Choose what each step verifies" gives epics and stories one move from `review` to `integration`, with `children-closed`. The acceptance leaves from `integration`, so an operator who copies the board cannot move an epic's last open story there. That is I-0503's fault.

- In `docs/operators/runbooks/change-the-board.md`, split that move in two: the story's as it is, the epic's with `rules: [criteria-ticked]` alone. Under "What each step does on this board", say that an epic follows its last story into `integration` while the story is still open, so the epic's move there has no `children-closed`, and its acceptance keeps it.
- In step 4 of "Add a state", say the same as a rule for any board: when the acceptance leaves from the state you add, give the epic's move into it no `children-closed`.
- Read the runbook's other examples for the same fault. The short `integration` example lists no rules on the move, and the lane's example is right already.
- In `design/system/workflow.md`, "An epic follows its stories" says an epic goes to `review` with its last open story. Say that it goes to the state the acceptance leaves from, which is `review` on the baseline and the lane on a board that has one. Say that the epic's move there has no `children-closed`, and link ADR-0397.

ADR-0394 §1 still shows `children-closed` in its outline. Leave it: an accepted ADR is not edited, and ADR-0397 §5 corrects it.

This task waits for none. Write the same two lines of the move as the task on the tests writes in `flai/cmd/testdata/e2e-suites-board.md`, as its `## Work` gives them.

## Done when

- No example in the runbook puts `children-closed` on an epic's move into the state the acceptance leaves from.
- The runbook's whole example, written over a scratch project's `design/workflows/board.md`, loads with no `workflow.` finding from `flai check`.
- `design/system/workflow.md` says where an epic goes with its last open story on the baseline and on a board with the lane.
- `updated` is today's date in both documents, and the markdown lint passes.

## Notes
