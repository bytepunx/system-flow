---
id: S-1034
type: story
nature: improvement
title: Threads flai writes about the merge queue, the lane, curation, strategic agents, the forge, and close-outs carry their steps as actions in place of commands to type
status: backlog
parent: E-0043
owner: alex
created: 2026-12-23T03:53:22Z
updated: 2026-12-23T04:25:14Z
transitions: []
tags: [cli]
topics: [dashboard, workflow]
touches: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/hostapi/contract_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/serve/lane.go, flai/internal/serve/lane_test.go, flai/internal/serve/curate.go, flai/internal/serve/curate_test.go, flai/internal/serve/role.go, flai/internal/serve/role_test.go, flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/internal/serve/analyze.go, flai/internal/serve/analyze_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md]
after: [S-1031]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 17
          cache_read: 104987
          cache_write: 16976
          cost: 0.0457
forecast:
  duration: 1h30m
  delivery: 2026-12-25T13:09:00Z
  basis: "Raised from flai forecast's 1h2m: writers in ten files across the queue, lane, roles, forge, and close-out, each text split between the operator's words and the agent's."
  by: system-flow
  at: 2026-12-23T04:12:22Z
finalized:
  by: alex
  at: 2026-12-23T04:25:14Z
---
# S-1034 Threads flai writes about the merge queue, the lane, curation, strategic agents, the forge, and close-outs carry their steps as actions in place of commands to type

## Goal

The rest of section A of E-0043's inventory gets its buttons: the threads and notices flai serve writes about the merge queue and the validating lane, curation, a strategic agent whose host action is off, the forge, a rebase at the lane's turn, and a close-out that cannot start. Each carries its steps as actions through methods the host API already has, in place of `flai queue resume`, `flai release --pending`, `flai host upgrade`, `flai curate`, `flai serve enable <action>`, `flai accept`, `flai story start`, and `flai verify`. Each button follows its run by the status that already shows it: the merge queue, the validating lane, the curator's page, the review page's rebase and resolve, and the story's agent dot.

## Acceptance criteria

- [ ] The merge queue's and the lane's hold threads (`queuePass.look` and `holdWords.behind` in `flai/internal/serve/mergequeue.go`, and `flai/internal/serve/lane.go`) carry `queue.hold` (to resume), `host.upgrade`, or `publish.run`, as each text asks, followed by the merge queue on the board.
- [ ] The curator's limit thread (`curateLimitText` in `flai/internal/serve/curate.go`) carries `curate.run`. The texts that tell the operator to turn on a strategic agent's host action (`flai/internal/serve/role.go`, `plan.go`, `analyze.go`, and `assistant.go`) carry `settings.action` for it, which the dashboard gates on `settings` as S-1032 draws it.
- [ ] The forge's threads (`flai/internal/serve/forge.go`) carry `settings.action` for `forge` and `accept.run` where they say so. The step `flai forge push` keeps its words until its own story gives it a method.
- [ ] The lane's rebase thread (`runRebase` and `threadText` in `flai/internal/serve/statejob.go`) carries `accept.resolve`. The close-out's answers (`verifyPass.answer` and `verifyPass.command` in `verifyjob.go`) carry `story.start` or `verify.run`, where the operator rather than the story's agent is meant to act.
- [ ] The operator's words in each of these threads describe what happened and give no command to type. The words a story's agent acts on keep their commands (epic outcome 5).
- [ ] Tests in each file's `_test.go` find the action with the right method and parameters. The operators guide and `docs/users/flai.md` say that these threads carry buttons.

## Tasks
- T-4397 Action constructors for queue.hold, publish.run, curate.run, settings.action, accept.run, story.start, and verify.run, checked against the host API
- T-4398 The merge queue's and the lane's hold threads carry Resume the queue, Upgrade flai, or Publish
- T-4399 The curator's limit thread carries Curate now, and the strategic agents' host action texts carry Turn on
- T-4400 The forge's threads carry Turn on forge and Accept
- T-4401 The lane's rebase thread carries Rebase and resolve, and the close-out's answers carry Start the story or Close out again
- T-4402 The operators guide and the flai user guide say the queue, lane, curator, strategic agent, forge, and close-out threads carry buttons

## Notes

The epic's proposed story 2, flai's writers in section A, second half. S-1033 does the first half. The rows with no method yet (`flai forge push`, `flai stream open`, `git worktree repair`, `flai serve budget clear`, `flai serve checks move`, `flai serve notify set`, and the main checkout) are left to their own stories.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/actions/action.go`, `action_test.go`, `flai/internal/hostapi/contract_test.go` | Criteria 1 to 4: the constructors this story's actions need, and their contract. One task writes them so that the writers do not each change `action.go`. |
| `flai/internal/serve/mergequeue.go`, `lane.go`, and their tests | Criterion 1. Layout: `queuePass.look`, `holdWords.behind`, and the lane's hold thread. |
| `flai/internal/serve/curate.go`, `role.go`, `plan.go`, `analyze.go`, `assistant.go`, and their tests | Criterion 2. Layout: `curateLimitText`, the activity-to-command map in `role.go`, and the `flai serve enable` texts in the others. |
| `flai/internal/serve/forge.go` and its test | Criterion 3. |
| `flai/internal/serve/statejob.go`, `verifyjob.go`, and their tests | Criterion 4. Layout: `runRebase`, `threadText`, `verifyPass.answer`, and `verifyPass.command`. S-1029, in progress, changes `statejob.go` too; a trial merge judges it. |
| `docs/operators/index.md`, `docs/users/flai.md` | Criterion 6. |
| `design/system/flai-cli.md` | Co-change, 63%: flai serve's threads are described there. |

Not taken: `docs/users/flai-reference.md` (23%), since no command or method changes. No folder touch.

`after`: S-1031. This story reads its action package and the thread functions that take actions.

Figures:

- Forecast 1h30m, raised from `flai forecast`'s 1h2m. Writers in ten files, each text split between the operator's words and the agent's, with a test for each. S-1033's first half is forecast at 1h15m for four files.
- Cost of delay: waiting for the epic's input on TH-1580.
