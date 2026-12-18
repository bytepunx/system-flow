---
title: Board
updated: 2026-12-18
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: review, kind: waiting, limit: true}
  - {name: validating, title: Validating, kind: waiting, limit: true, runs: {suites: [integration, smoke], kluster: [deploy, checks]}}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit], rules: [criteria-present, not-draft, after-done]}
  - {from: ready, to: in-progress, effects: [pull], rules: [not-blocked, not-held, task-after]}
  - from: in-progress
    to: review
    rules: [has-task, no-open-question, clean-worktree, criteria-ticked, kluster-verified]
    verify: {suites: all, severity: warn}
  - {from: review, to: validating, types: [story], by: [flai, operator], rules: [children-closed, criteria-ticked]}
  - {from: review, to: validating, types: [epic], rules: [criteria-ticked]}
  - {from: validating, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [children-closed, criteria-ticked], verify: all}
  - {from: review, to: done, types: [task], rules: [children-closed]}
  - {from: in-progress, to: done, types: [task], rules: [children-closed]}
  - {from: review, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: validating, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: validating, to: review, types: [epic, story], rules: [reason-given]}
  - {from: in-progress, to: ready, rules: [criteria-present, not-draft, after-done]}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, in-progress], to: cancelled, effects: [cancel], rules: [reason-given]}
  - {from: [review, validating], to: cancelled, by: [cascade], effects: [cancel], rules: [reason-given]}
  - {from: cancelled, to: backlog, effects: [reopen], rules: [parent-open]}
verify_at: {batch: all, ci: all}
timers:
  - {name: lead, title: Lead time, from: created, to: completed}
  - {name: cycle, title: Cycle time, from: {first: in-progress}, to: completed}
  - {name: queue, title: Queue time, sum: [ready], until: {first: in-progress}}
  - {name: review, title: Review time, sum: [review]}
---

# Board

The baseline board with ADR-0394's validating lane after `review`: `validating`, of the waiting kind, with a WIP limit, is the only state a story's or an epic's acceptance leaves from. Stories and epics move from `review` into it; a story only as flai serve or the operator moves it. An epic's move into it has no `children-closed` rule, unlike the outline in ADR-0394 §1, since the epic follows its last story there while that story is still open; its acceptance keeps the rule. Each of `review` and `validating` sends a story back to `in-progress`, `validating` returns a story to `review` with no effect, and both go to `cancelled` as a parent's cancellation takes them along. Tasks still go from `review` to `done` as the baseline has them. The `integration` and `smoke` suites and the cluster's deploy and checks run on entry into `validating`, not `review`, as ADR-0394 §1 places them.

S-1011's tests load this file, with `workflow.Parse` or `workflow.Load` from a project whose `design/workflows/board.md` it is, to show that flai reads the state the acceptance leaves from by its role: a story in `review` waits for its approval and is neither rebased nor resolved, and one in `validating` is. S-1012's tests read the lane from it by its role (`Workflow.Lane`): `validating`, entered from `review`.
