---
id: S-1034
type: story
nature: improvement
title: Threads flai writes about the merge queue, the lane, curation, strategic agents, the forge, and close-outs carry their steps as actions in place of commands to type
status: done
parent: E-0043
owner: alex
created: 2026-12-23T03:53:22Z
updated: 2026-12-24T21:10:16Z
transitions:
  - to: ready
    at: 2026-12-23T04:26:05Z
    by: alex
  - to: in-progress
    at: 2026-12-24T16:28:30Z
    by: agent-S-1034
  - to: review
    at: 2026-12-24T18:38:25Z
    by: agent-S-1034
  - to: validate
    at: 2026-12-24T21:09:37Z
    by: flai
  - to: done
    at: 2026-12-24T21:10:16Z
    by: alex
tags: [cli]
topics: [dashboard, workflow]
touches: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/hostapi/contract_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/serve/lane_test.go, flai/internal/serve/curate.go, flai/internal/serve/curate_test.go, flai/internal/serve/role.go, flai/internal/serve/role_test.go, flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/internal/serve/analyze.go, flai/internal/serve/analyze_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md, flai/internal/mergequeue/bisect.go, flai/internal/mergequeue/bisect_test.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/orchestrate_hold_test.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/serve/forgemerge.go, flai/internal/serve/forgemerge_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/cmd/analyze_test.go, flai/cmd/assistant_test.go, flai/cmd/curate_test.go, flai/cmd/plan_test.go, flai/cmd/role_test.go, flai/internal/serve/assistanthost_test.go, flai/internal/mergequeue/preflight.go, flai/internal/mergequeue/preflight_test.go, flai/internal/forge/pullrequest.go, flai/internal/forge/pullrequest_test.go, design/issues/I-0538-flai-check-finds-narrative-state-outside-the-story-at-close-out.md, design/issues/summary.md]
after: [S-1031]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 7808
  priced_by: harness
  turns:
    - day: 2026-12-24
      ceremony: 7
      work: 195
  subagents:
    - type: general-purpose
      runs: 6
      calls: 274
      cost: 13.1328
      last: 2026-12-24T16:56:24Z
  models:
    - model: claude-opus-5-5
      input: 5045
      output: 265867
      cache_read: 70802660
      cache_write: 2533340
      cost: 34.071
  strategic:
    - kind: orchestrator
      seconds: 12
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 17
          cache_read: 104987
          cache_write: 16976
          cost: 0.0457
        - model: claude-opus-5-6
          input: 2
          output: 6
          cache_read: 39387
          cache_write: 11969
          cost: 0.0461
forecast:
  duration: 2h
  delivery: 2026-12-24T19:07:00Z
  basis: "Its own forecast of 2h; 2nd in the pull order with an in-progress limit of 4, behind S-1014 and S-0241."
  by: flai
  at: 2026-12-24T16:28:25Z
finalized:
  by: alex
  at: 2026-12-23T04:25:14Z
---
# S-1034 Threads flai writes about the merge queue, the lane, curation, strategic agents, the forge, and close-outs carry their steps as actions in place of commands to type

## Goal

The rest of section A of E-0043's inventory gets its buttons: the threads and notices flai serve writes about the merge queue and the validating lane, curation, a strategic agent whose host action is off, the forge, a rebase at the lane's turn, and a close-out that cannot start. Each carries its steps as actions through methods the host API already has, in place of `flai queue resume`, `flai release --pending`, `flai host upgrade`, `flai curate`, `flai serve enable <action>`, `flai accept`, `flai story start`, and `flai verify`. Each button follows its run by the status that already shows it: the merge queue, the validating lane, the curator's page, the review page's rebase and resolve, and the story's agent dot.

## Acceptance criteria

- [x] The merge queue's and the lane's hold threads (`queuePass.look` and `holdWords.behind` in `flai/internal/serve/mergequeue.go`, and `flai/internal/serve/lane.go`) carry `queue.hold` (to resume), `host.upgrade`, or `publish.run`, as each text asks, followed by the merge queue on the board.
- [x] The curator's limit thread (`curateLimitText` in `flai/internal/serve/curate.go`) carries `curate.run`. The texts that tell the operator to turn on a strategic agent's host action (`flai/internal/serve/role.go`, `plan.go`, `analyze.go`, and `assistant.go`) carry `settings.action` for it, which the dashboard gates on `settings` as S-1032 draws it.
- [x] The forge's threads (`flai/internal/serve/forge.go`) carry `settings.action` for `forge` and `accept.run` where they say so. The step `flai forge push` keeps its words until its own story gives it a method.
- [x] The lane's rebase thread (`runRebase` and `threadText` in `flai/internal/serve/statejob.go`) carries `accept.resolve`. The close-out's answers (`verifyPass.answer` and `verifyPass.command` in `verifyjob.go`) carry `story.start` or `verify.run`, where the operator rather than the story's agent is meant to act.
- [x] The texts TH-1582 group 2c added (inventory rows A31, B52–B54, B58, B59, B85, and B86 in `design/system/flaiover-dashboard.md`) carry their actions: the bisect's texts in `flai/internal/mergequeue/bisect.go` carry `verify.run` and `queue.add`; `orchestrateOn` in `flai/internal/serve/orchestrate_hold.go` carries `settings.action` for `orchestrate`; `merger.go`'s refusals carry `settings.action` for `template-upgrade` or `rebase-merge`, or `upgrade.start`; `forgemerge.go`'s carry `settings.action` for `forge` and `accept.run`; and `resolvejob.go`'s `resolveRefusal` and `rebase` name no command for the operator.
- [x] The operator's words in each of these threads describe what happened and give no command to type. The words a story's agent acts on keep their commands (epic outcome 5).
- [x] Tests in each file's `_test.go` find the action with the right method and parameters. The operators guide and `docs/users/flai.md` say that these threads carry buttons.

## Tasks
- T-4397 Action constructors for queue.hold, publish.run, curate.run, settings.action, accept.run, story.start, and verify.run, checked against the host API
- T-4398 The merge queue's and the lane's hold threads carry Resume the queue, Upgrade flai, or Publish
- T-4399 The curator's limit thread carries Curate now, and the strategic agents' host action texts carry Turn on
- T-4400 The forge's threads carry Turn on forge and Accept
- T-4401 The lane's rebase thread carries Rebase and resolve, and the close-out's answers carry Start the story or Close out again
- T-4402 The operators guide and the flai user guide say the queue, lane, curator, strategic agent, forge, and close-out threads carry buttons
- T-4483 The bisect's send-back, the orchestrator's and the merger's refusals, the forge merge refusals, and the resolve job's refusals carry their actions

## Notes

The epic's proposed story 2, flai's writers in section A, second half. S-1033 does the first half. The rows with no method yet (`flai forge push`, `flai stream open`, `git worktree repair`, `flai serve budget clear`, `flai serve checks move`, `flai serve notify set`, and the main checkout) are left to their own stories.

### Planning

Revisited by planner-E-0043 on 2026-12-23 for TH-1582 group 2c, which the operator confirmed: this story takes rows A5, A6, A17, A20–A23, A31, B34–B40, B52–B60, B85, and B86, and is widened to `mergequeue/bisect.go`, `orchestrate_hold.go`, and `merger.go`. Criterion 5 and task T-4483 were added for the rows it did not cover; the other criteria are as they were. Row B41, which the group's B40 resembles, goes to S-1056 with the other refusals flai serve gives when it cannot start an agent (TH-1582 group 5a).

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/actions/action.go`, `action_test.go`, `flai/internal/hostapi/contract_test.go` | Criteria 1 to 5: the constructors this story's actions need, and their contract. One task writes them so that the writers do not each change `action.go`. |
| `flai/internal/serve/mergequeue.go`, `lane.go`, and their tests | Criterion 1. Layout: `queuePass.look`, `holdWords.behind`, and the lane's hold thread. |
| `flai/internal/serve/curate.go`, `role.go`, `plan.go`, `analyze.go`, `assistant.go`, and their tests | Criterion 2. Layout: `curateLimitText`, the activity-to-command map in `role.go`, and the `flai serve enable` texts in the others. |
| `flai/internal/serve/forge.go` and its test | Criterion 3. |
| `flai/internal/serve/statejob.go`, `verifyjob.go`, and their tests | Criterion 4. Layout: `runRebase`, `threadText`, `verifyPass.answer`, and `verifyPass.command`. S-1029, in progress, changes `statejob.go` too; a trial merge judges it. |
| `flai/internal/mergequeue/bisect.go`, `flai/internal/serve/orchestrate_hold.go`, `merger.go`, and their tests | Declared by TH-1582 group 2c. Criterion 5: rows A31, B52, B53, and B54. |
| `flai/internal/serve/forgemerge.go`, `resolvejob.go`, and their tests | Layout, added. Criterion 5: rows B85 and B86 are in `forgemerge.go`, and B58 and B59 in `resolvejob.go`, which group 2c gives this story though its list of files leaves them out. S-1031 and S-1043 change `resolvejob.go` too; a trial merge judges it. |
| `docs/operators/index.md`, `docs/users/flai.md` | Criterion 7. |
| `design/system/flai-cli.md` | Co-change, 63%: flai serve's threads are described there. |

Not taken: `docs/users/flai-reference.md` (23%), since no command or method changes. No folder touch.

Tasks in three layers: T-4397; then T-4398, T-4399, T-4400, T-4401, and T-4483; then T-4402.

`after`: S-1031. This story reads its action package and the thread functions that take actions.

Figures:

- Forecast 2h, raised from `flai forecast`'s 1h4m and from the 1h30m it had before the widening. There are writers in ten files, plus eight texts in five more files. Each text is split between the operator's words and the agent's, with a test for each.
- Cost of delay: waiting for the epic's input on TH-1580.
- 2026-12-24T21:09:37Z: moved to validate: approved by alex at 2026-12-24T21:07:44Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
