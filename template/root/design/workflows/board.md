---
title: Board
updated: 2026-12-22
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: review, kind: waiting, limit: true}
  - {name: validate, aliases: [validating], kind: waiting, limit: true, runs: {suites: [integration, smoke], kluster: [deploy, checks]}}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit], rules: [criteria-present, not-draft, after-done]}
  - {from: ready, to: in-progress, effects: [pull], rules: [not-blocked, not-held, task-after]}
  - from: in-progress
    to: review
    rules: [has-task, no-open-question, clean-worktree, rebased, criteria-ticked, kluster-verified]
    verify: {suites: all, severity: warn}
  - {from: review, to: validate, types: [story], by: [flai, operator], rules: [children-closed, criteria-ticked]}
  - {from: review, to: validate, types: [epic], rules: [criteria-ticked]}
  - {from: validate, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [children-closed, criteria-ticked, kluster-verified], verify: all}
  - {from: review, to: done, types: [task], rules: [children-closed]}
  - {from: in-progress, to: done, types: [task], rules: [children-closed]}
  - {from: review, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: validate, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: validate, to: review, types: [epic, story], rules: [reason-given]}
  - {from: in-progress, to: ready, rules: [criteria-present, not-draft, after-done]}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, in-progress], to: cancelled, effects: [cancel], rules: [reason-given]}
  - {from: [review, validate], to: cancelled, by: [cascade], effects: [cancel], rules: [reason-given]}
  - {from: cancelled, to: backlog, effects: [reopen], rules: [parent-open]}
verify_at: {batch: all, ci: all}
timers:
  - {name: lead, title: Lead time, from: created, to: completed}
  - {name: cycle, title: Cycle time, from: {first: in-progress}, to: completed}
  - {name: queue, title: Queue time, sum: [ready], until: {first: in-progress}}
  - {name: review, title: Review time, sum: [review]}
---

# Board

This is the project's board: its states, the transitions between them, the rules each move passes, and the timers flai measures over every item's history, as ADR-0301 states it. It is the baseline workflow flai carries in its binary, with one addition: the validating lane after `review` (ADR-0394). A project with no `design/workflows/board.md` of its own runs the baseline, which has no lane.

`validate` is the validating lane. Its alias `validating` is the name it had before, so an item whose history says `validating` still reads as having been in it (ADR-0301 §6). It is a state of the waiting kind with a WIP limit. A story's or an epic's acceptance leaves from it alone. A story waits in `review` for its approval and its turn. flai serve or the operator moves an approved story into the lane, and no agent does. On entry flai serve rebases the story over main, runs the `integration` and `smoke` suites and the cluster's deploy and checks, and lands the story when they pass. An epic follows its last story into the lane. Its move there has no `children-closed` rule, since that story is still open then; its acceptance keeps the rule (ADR-0397 §5). A story in the lane goes back to `in-progress` with a reason, or back to `review` when its landing was refused for a reason of its own. A task never enters the lane: it goes from `review` to `done`.

The lane's limit lives in `wip/kanban/board.md`, as every limit does. A lane whose limit that file does not set has the limit 1. `flai board limit validate <n>` changes it, and so does the lane's menu on the dashboard's board. flai serve never pulls past the limit.

`verify` on a transition names the test suites a move by it needs its last `flai verify` to have passed, `all` for every suite, and `warn` lets the move go with a warning; `runs` on a state names what flai runs when a story enters it, suites and the cluster's deploy and checks; `verify_at` names the suites the merge queue's batch, the publish, and CI run (ADR-0312 §8). A move by a transition with `verify` needs those suites passed at the story's head, and the close-out runs the suites the moves out of the story's state need. The mapping form of `verify` may also give `when`, path patterns for each suite it conditions, such as `when: {integration: ["src/**"]}`. While the merge queue can batch, a move then needs such a suite only for a story whose claim or changed paths match one of its patterns, and leaves the suite's tiers to the batch otherwise, as ADR-0359 states it. Once any transition's `verify` gives `when`, flai ignores `queue` and `when` on every test tier in `system-flow.yaml`. This file gives no `when`, and a flai older than the release that reads it refuses a file that gives it. A state's `runs` starts flai serve's state job when a story enters the state, which runs its suites and the cluster's steps and sends the story back when one fails.

The move to review refuses a story whose branch has not rebased onto the main branch, as `rebased` says. It refuses while a rebase is unfinished in the story's worktree, and while the branch lacks a commit of main that changes paths outside flai's folders, or under them that the branch changes too. `flai stream sync` rebases the branch onto main and lists what stops it.

The move to review refuses a story with an acceptance criterion neither ticked nor waived by the operator, as `criteria-ticked` at its default says (ADR-0379). `{rule: criteria-ticked, severity: warn}` warns instead.

flai reads only the front matter. This body is prose for the operator: why the board is shaped as it is, and what changing it means.
