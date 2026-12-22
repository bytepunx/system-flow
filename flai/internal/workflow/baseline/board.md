---
title: Board
updated: 2026-12-22
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: review, kind: waiting, limit: true, runs: {kluster: [deploy, checks]}}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit], rules: [criteria-present, not-draft, after-done]}
  - {from: ready, to: in-progress, effects: [pull], rules: [not-blocked, not-held, task-after]}
  - from: in-progress
    to: review
    rules: [has-task, no-open-question, clean-worktree, rebased, criteria-ticked, kluster-verified]
    verify: {suites: all, severity: warn}
  - {from: review, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [children-closed, criteria-ticked], verify: all}
  - {from: review, to: done, types: [task], rules: [children-closed]}
  - {from: in-progress, to: done, types: [task], rules: [children-closed]}
  - {from: review, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: in-progress, to: ready, rules: [criteria-present, not-draft, after-done]}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, in-progress], to: cancelled, effects: [cancel], rules: [reason-given]}
  - {from: review, to: cancelled, by: [cascade], effects: [cancel], rules: [reason-given]}
  - {from: cancelled, to: backlog, effects: [reopen], rules: [parent-open]}
verify_at: {batch: all, ci: all}
timers:
  - {name: lead, title: Lead time, from: created, to: completed}
  - {name: cycle, title: Cycle time, from: {first: in-progress}, to: completed}
  - {name: queue, title: Queue time, sum: [ready], until: {first: in-progress}}
  - {name: review, title: Review time, sum: [review]}
---

# Board

This is the baseline workflow flai carries in its binary: today's board, with its six states, the transitions between them, the rules each move passes, and the timers flai measures over every item's history, as ADR-0301 states it. A project with no `design/workflows/board.md` of its own runs it.

`verify` on a transition names the test suites a move by it needs its last `flai verify` to have passed, `all` for every suite, and `warn` lets the move go with a warning; `runs` on a state names what flai runs when a story enters it, suites and the cluster's deploy and checks; `verify_at` names the suites the merge queue's batch, the publish, and CI run. The values here are today's behaviour, as ADR-0312 §8 states it. A move by a transition with `verify` needs those suites passed at the story's head, and the close-out runs the suites the moves out of the story's state need. The mapping form of `verify` may also give `when`, path patterns for each suite it conditions, such as `when: {integration: ["src/**"]}`. While the merge queue can batch, a move then needs such a suite only for a story whose claim or changed paths match one of its patterns, and leaves the suite's tiers to the batch otherwise, as ADR-0359 states it. Once any transition's `verify` gives `when`, flai ignores `queue` and `when` on every test tier in `system-flow.yaml`. The baseline gives no `when`, and a flai older than the release that reads it refuses a file that gives it. A state's `runs` starts flai serve's state job when a story enters the state, which runs its suites and the cluster's steps and sends the story back when one fails; nothing else reads them to decide a run yet.

The move to review refuses a story whose branch has not rebased onto the main branch, as `rebased` says. It refuses while a rebase is unfinished in the story's worktree, and while the branch lacks a commit of main that changes paths outside flai's folders, or under them that the branch changes too. `flai stream sync` rebases the branch onto main and lists what stops it.

The move to review refuses a story with an acceptance criterion neither ticked nor waived by the operator, as `criteria-ticked` at its default says (ADR-0379). `{rule: criteria-ticked, severity: warn}` warns instead.

flai reads only the front matter. This body is prose for the operator: why the board is shaped as it is, and what changing it means.
