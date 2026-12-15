---
id: T-4106
type: task
nature: remediation
title: Tell agents and operators that review needs every criterion ticked or waived by the operator
status: done
parent: S-0969
owner: alex
created: 2026-12-15T20:25:50Z
updated: 2026-12-15T21:20:23Z
transitions:
  - to: ready
    at: 2026-12-15T21:20:16Z
    by: agent-S-0969
  - to: in-progress
    at: 2026-12-15T21:20:16Z
    by: agent-S-0969
  - to: done
    at: 2026-12-15T21:20:23Z
    by: agent-S-0969
stream: S-0969
tags: [cli, dashboard]
touches: [design/conventions/work-management.md, template/root/design/conventions/work-management.md, docs/users/flai.md, docs/users/flaiover.md, docs/operators/runbooks/change-the-board.md]
after: [T-4103, T-4104, T-4105]
usage:
  source: log
  seconds: 7
  estimated: true
  priced_by: harness
  models: []
---
# T-4106 Tell agents and operators that review needs every criterion ticked or waived by the operator

## Work

Write what T-4101 to T-4105 built where agents and operators read it.

- `design/conventions/work-management.md` and its template copy `template/root/design/conventions/work-management.md`, § Rules: replace "The move to `review` warns when a criterion is unticked" and the tick rule's "leave it unticked and say why in the story's notes" with the new duty. Tick each criterion verified. For one that cannot be verified, say why in the story's notes and ask the operator on a thread on the story with `thread_open` and `operator_only: true`, naming each criterion and why, then end as for any question; move to review only once the operator has waived it. Never move a story to review past an unticked criterion, and never ask another agent to.
- `docs/users/flai.md` § Ticking acceptance criteria: `flai criteria waive` and `unwaive`, who may run them, and the refusal at review. Update the workflow file examples in § Tiers left to the merge queue and § The merge queue, and § What flai says of the namespace before review where it names the warning.
- `docs/users/flaiover.md` § The item page and § Reviewing a story: the waive control.
- `docs/operators/runbooks/change-the-board.md`: the examples that show `criteria-ticked` at `severity: warn` on the move to review, and how a project keeps the warning if it wants it.

Waits for T-4103, T-4104, and T-4105: it describes the guard's refusal, the rule, and the dashboard's control as they were built.

## Done when

- No convention, template copy, or doc says the move to review only warns of an unticked criterion, except as a project's own `severity: warn` choice.
- `flai check --strict` and the markdown lint pass on the changed files, and `flai test` passes on them.

## Notes
