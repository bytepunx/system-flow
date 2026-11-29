---
title: Board
updated: 2026-11-28
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: review, kind: waiting, limit: true}
  - {name: integration, title: Integration, kind: waiting, runs: {suites: [integration, smoke], kluster: [deploy, checks]}}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit], rules: [criteria-present, not-draft, after-done]}
  - {from: ready, to: in-progress, effects: [pull], rules: [not-blocked, not-held, task-after]}
  - from: in-progress
    to: review
    rules: [has-task, no-open-question, clean-worktree, {rule: criteria-ticked, severity: warn}]
    verify: [static, behavior]
  - {from: review, to: integration, types: [epic, story], rules: [children-closed, criteria-ticked], verify: [static, behavior]}
  - {from: integration, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [children-closed, criteria-ticked, kluster-verified], verify: [static, behavior]}
  - {from: review, to: done, types: [task], rules: [children-closed]}
  - {from: in-progress, to: done, types: [task], rules: [children-closed]}
  - {from: review, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: integration, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: in-progress, to: ready, rules: [criteria-present, not-draft, after-done]}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, in-progress], to: cancelled, effects: [cancel], rules: [reason-given]}
  - {from: [review, integration], to: cancelled, by: [cascade], effects: [cancel], rules: [reason-given]}
  - {from: cancelled, to: backlog, effects: [reopen], rules: [parent-open]}
verify_at: {batch: [static, behavior], publish: [integration, smoke], ci: all}
timers:
  - {name: lead, title: Lead time, from: created, to: completed}
  - {name: cycle, title: Cycle time, from: {first: in-progress}, to: completed}
  - {name: queue, title: Queue time, sum: [ready], until: {first: in-progress}}
  - {name: review, title: Review time, sum: [review]}
---

# Board

The template's baseline board with the slow suites moved out of review, as ADR-0312's consequences describe it. The move to `review` needs only the fast suites, `static` and `behavior`, and refuses until they pass at the story's head, so a story's close-out runs no other. A state `integration`, of the waiting kind, sits between `review` and `done`: entering it runs the `integration` and `smoke` suites and the cluster's deploy and checks, which are skipped where no cluster is configured, and a failure there sends the story back to `in-progress`. The acceptance leaves from `integration` and needs only the fast suites, so a change to main that only the slow suites select does not hold it. The cluster's rule `kluster-verified` moves from the move to review to the acceptance, since the cluster deploys on entering `integration`. The batch runs the fast suites, the publish runs the slow ones at main's head before it tags, and CI runs every suite.

S-0815's end-to-end test, `flai/cmd/suites_e2e_test.go`, renders the template into a new project, writes this file over its `design/workflows/board.md`, and checks that the close-out, the acceptance, and the publish each run what this file names.
