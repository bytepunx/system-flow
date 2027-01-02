---
title: Board
updated: 2027-01-02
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
    rules: [has-task, no-open-question, clean-worktree, criteria-ticked, kluster-verified]
    verify: {suites: [static, behavior], severity: warn}
  - {from: review, to: validate, types: [story], by: [flai, operator], rules: [children-closed, criteria-ticked], verify: {suites: [static, behavior], severity: warn}}
  - {from: review, to: validate, types: [epic], rules: [criteria-ticked]}
  - {from: validate, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [children-closed, criteria-ticked, kluster-verified], verify: {suites: all, when: {integration: ["flai/**", "template/**"], smoke: ["flai/**", "template/**"]}}}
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

This is this repository's board: its states, the transitions between them, the rules each move passes, and the timers flai measures over every item's history, as ADR-0301 states it. It is the template's board, which is the baseline workflow flai carries in its binary with the validating lane after `review` (ADR-0394), with two additions of this repository's own: the suites the moves before the lane name, and `when` on the acceptance's `verify`. Both are described below. A project with no `design/workflows/board.md` of its own runs the baseline, which has no lane.

`validate` is the validating lane. Its alias `validating` is the name it had before, so an item whose history says `validating` still reads as having been in it (ADR-0301 §6). It is a state of the waiting kind with a WIP limit. A story's or an epic's acceptance leaves from it alone. A story waits in `review` for its approval and its turn. flai serve or the operator moves an approved story into the lane, and no agent does. On entry flai serve rebases the story over main, runs the `integration` and `smoke` suites and the cluster's deploy and checks, and lands the story when they pass. An epic follows its last story into the lane. Its move there has no `children-closed` rule, since that story is still open then; its acceptance keeps the rule (ADR-0397 §5). A story in the lane goes back to `in-progress` with a reason, or back to `review` when its landing was refused for a reason of its own. A task never enters the lane: it goes from `review` to `done`.

The lane's limit lives in `wip/kanban/board.md`, as every limit does. A lane whose limit that file does not set has the limit 1. `flai board limit validate <n>` changes it, and so does the lane's menu on the dashboard's board. flai serve never pulls past the limit.

`verify` on a transition names the test suites a move by it needs its last `flai verify` to have passed, `all` for every suite, and `warn` lets the move go with a warning; `runs` on a state names what flai runs when a story enters it, suites and the cluster's deploy and checks; `verify_at` names the suites the merge queue's batch, the publish, and CI run (ADR-0312 §8). A move by a transition with `verify` needs those suites passed at the story's head, and the close-out runs the suites the moves out of the story's state need. A state's `runs` starts flai serve's state job when a story enters the state, which runs its suites and the cluster's steps and sends the story back when one fails.

In this repository no close-out runs an integration tier, nor the tests of a package that only imports a changed one. Those first run in the lane, with the whole `integration` suite and `smoke` (ADR-0411, ADR-0409). What each step runs, for a story whose paths select it:

| Step | Suites |
|------|--------|
| The close-out, in progress or in review | `static` and `behavior`. Its Go tests are the `go-test` tier: those of the changed packages alone, with `-short`, which skips each test that needs real git or the monorepo, and, for a change to a source of the settings index, the few `settings-index` tests of `flai/cmd`, and, for a change to a Go file that is neither a test nor under `testdata`, the one `source-size` test of `flai/internal/check`, and, for a change to a Go file that is no test in `flai/cmd`, `flai/internal/serve`, or `flai/internal/hostapi`, to the operators guide (`docs/operators/index.md`), or to the flai reference (`docs/users/flai-reference.md`), the `operator-text` tests of `flai/internal/serve`. All four run on two cores |
| The lane, `validate` | `integration`, the whole Go suite on four cores, and `smoke` |

The move to review names the first two, so a close-out neither runs `integration` or `smoke` nor is asked for them. The story's move from `review` into the lane names the same two. A close-out runs the suites of the moves out of the state the story is in, so without that `verify` one asked for in review, such as Rebase and resolve, would run every suite. Both give `warn`, as the move to review did before.

Two kinds of broken test pass the close-out and fail in the lane: a test in a package that imports a changed one, and a test that needs real git. The lane sends the story back to `in-progress` with a thread that names the test. To find one before the close-out, `flai test --suite integration-changed <paths>` runs every test of the changed packages and of those that import them. No move names that suite, so no close-out runs it.

The acceptance keeps `suites: all`. flai serve judges whether a story in review may enter the lane by the suites the acceptance lists, and a story there has not run `integration` or `smoke` yet, so listing them would keep every story out. Under `all`, the lane's own landing needs its job passed at the story's head, and an acceptance by hand from the lane is refused as `verify_suites` until the lane's suites passed there. Those two are the only gates that hold a story which broke either kind.

`when` in the acceptance's `verify` is ADR-0359's: while the merge queue can batch, the acceptance needs `integration` and `smoke` only for a story that touches or changes `flai/` or `template/`. With the lane the merge queue builds no batch, so `when` leaves nothing out today. `runs` takes no `when`: the lane's job names both suites, and runs only the tiers the story's paths select, so a story that changes neither `flai/` nor `template/`, nor a script the two run, runs none of them there.

The move to review refuses a story with an acceptance criterion neither ticked nor waived by the operator, as `criteria-ticked` at its default says (ADR-0379). `{rule: criteria-ticked, severity: warn}` warns instead.

flai reads only the front matter. This body is prose for the operator: why the board is shaped as it is, and what changing it means.
