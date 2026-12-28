---
id: S-1035
type: story
nature: improvement
title: A refusal the host API returns carries its steps as actions, and one it could only explain on the host carries the command's own output
status: done
parent: E-0043
owner: alex
created: 2026-12-23T03:54:17Z
updated: 2026-12-24T21:54:39Z
transitions:
  - to: ready
    at: 2026-12-23T04:26:06Z
    by: alex
  - to: in-progress
    at: 2026-12-24T16:28:30Z
    by: agent-S-1035
  - to: review
    at: 2026-12-24T19:12:27Z
    by: agent-S-1035
  - to: validate
    at: 2026-12-24T21:10:41Z
    by: flai
  - to: in-progress
    at: 2026-12-24T21:10:51Z
    by: flai
  - to: review
    at: 2026-12-24T21:50:49Z
    by: agent-S-1035
  - to: validate
    at: 2026-12-24T21:54:15Z
    by: flai
  - to: done
    at: 2026-12-24T21:54:39Z
    by: alex
tags: [cli]
topics: [dashboard, acceptance]
touches: [flai/internal/hostapi/writes_outcome.go, flai/internal/hostapi/writes_outcome_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_test.go, flai/cmd/accept.go, flai/cmd/accept_test.go, flai/cmd/accept_resolve.go, flai/cmd/accept_resolve_test.go, flai/cmd/accept_remote.go, flai/cmd/accept_remote_test.go, flai/cmd/accept_markdown.go, flai/cmd/accept_markdown_test.go, flai/internal/hostapi/writes_items_test.go, flai/internal/hostapi/writes_describe.go, flai/internal/hostapi/writes_describe_test.go, docs/users/flai-reference.md, design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/users/flai.md, flai/cmd/move.go, flai/cmd/move_test.go, flai/cmd/release.go, flai/cmd/release_pending_test.go, flai/cmd/release_moved_test.go, flai/cmd/release_push_action_test.go, flai/cmd/upgrade.go, flai/cmd/upgrade_test.go, flai/cmd/verify.go, flai/cmd/verify_test.go, flai/cmd/stream.go, flai/cmd/stream_open_test.go, flai/cmd/kluster.go, flai/cmd/kluster_test.go, flai/cmd/test.go, flai/cmd/test_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/mergequeue/state.go, flai/internal/mergequeue/state_test.go, flai/internal/mergequeue/land.go, flai/internal/mergequeue/land_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/hostapi/components.go, flai/internal/hostapi/components_test.go, flai/internal/hostapi/images.go, flai/internal/hostapi/images_test.go, flai/internal/hostapi/assistant.go, flai/internal/hostapi/assistant_test.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/kluster_test.go, flai/cmd/refusal.go, flai/cmd/refusal_test.go, flai/cmd/root.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/writes_run.go, flai/internal/actions/refusal.go, flai/internal/actions/refusal_test.go, flai/internal/hostapi/contract_test.go, flai/cmd/accept_refusal.go, flai/internal/actions/refusal_command.go, flai/internal/actions/refusal_settings.go, flai/cmd/hostapi.go]
after: [S-1031]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 12249
  priced_by: harness
  turns:
    - day: 2026-12-24
      ceremony: 10
      work: 197
  subagents:
    - type: general-purpose
      runs: 10
      calls: 418
      cost: 21.1536
      last: 2026-12-24T18:48:06Z
  models:
    - model: claude-opus-5-5
      input: 5040
      output: 374254
      cache_read: 78035237
      cache_write: 3211507
      cost: 42.487
  strategic:
    - kind: orchestrator
      seconds: 51
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 16
          output: 101
          cache_read: 564390
          cache_write: 77441
          cost: 0.2407
        - model: claude-opus-5-6
          input: 1
          output: 5
          cache_read: 39387
          cache_write: 11969
          cost: 0.0461
forecast:
  duration: 3h30m
  delivery: 2026-12-24T21:06:00Z
  basis: "Its own forecast of 3h30m; 3rd in the pull order with an in-progress limit of 4, behind S-1014, S-0241 and S-1034."
  by: flai
  at: 2026-12-24T16:28:25Z
finalized:
  by: alex
  at: 2026-12-23T04:25:17Z
---
# S-1035 A refusal the host API returns carries its steps as actions, and one it could only explain on the host carries the command's own output

## Goal

When the host API refuses a write, its refusal says what to do next as actions in `channel.Error.data`, in the shape S-1030's ADR decides, instead of a command for the operator to type. A write refused because its host action is off carries **Turn on** for that action, beside the `{action, enable}` that `notEnabled` already returns. An acceptance refused for something the operator can fix carries **Accept again**, and one that needs a newer flai carries **Upgrade flai**. A test or verify result that today says "run `flai test --json` on the host to see why" returns the command's own output instead.

This is section B of E-0043's inventory, flai's half. S-1036 draws these actions on every page that shows a refusal.

## Acceptance criteria

- [x] A refusal for a host action that is off (`notEnabled` in `flai/internal/hostapi/writes_outcome.go`, and its host-wide variant in `writes_methods.go`) carries a `settings.action` action for that host action, except for the host actions the operators guide keeps in a shell, which carry the guide's reason instead.
- [x] `flai accept`'s refusals that end "then run `flai accept <id>` again" (`flai/cmd/accept.go`, `accept_remote.go`, and `accept_markdown.go`) and `accept_resolve.go`'s "accept it with `flai accept`" and "upgrade with `flai self-upgrade`" carry `accept.run` or `host.upgrade`. They carry them in the output `accept.run` reads, and `accept.run` (`flai/internal/hostapi/writes_items.go`) returns them in its refusal's data. The CLI's own words for a shell user stay.
- [x] `testResult`, `verifyResult`, and `verifyStored` (`flai/internal/hostapi/writes_describe.go`) return the command's standard error, cut to a bounded length, in place of telling the operator to run it on the host to see why.
- [x] The refusals TH-1582 group 2d added (inventory rows B2, B12–B14, B16–B19, B21, B22, B29, B30, B32, B88, B90, B91, and B95–B100 in `design/system/flaiover-dashboard.md`) carry their actions: those of `flai move`, `flai release`, `flai upgrade`, `flai verify`, `flai stream open`, `flai kluster`, and `flai test` (`flai/cmd`), of the preview (`flai/internal/preview/accept.go`), of the merge queue (`flai/internal/mergequeue/state.go`, `land.go`, and `eligible.go`), and the host API's own in `components.go`, `images.go`, `assistant.go`, and `kluster.go`. Every write method that runs a flai command returns the actions the command emitted in its refusal's data. The `flai stream open` steps are S-1043's; `--without-queue-tiers` and `--without-kluster` stay in a shell, with their reasons.
- [x] Tests cover each refusal's actions and the returned output. `docs/users/flai-reference.md` (`### flai hostapi`) and the dashboard design's channel section describe a refusal's actions.

## Tasks
- T-4403 A refusal for a host action that is off carries Turn on for it, or the operators guide's reason for a shell-only one
- T-4404 flai accept's fixable refusals carry Accept again or Upgrade flai in the output accept.run reads
- T-4405 Test and verify results return the command's standard error in place of telling the operator to run it on the host
- T-4406 accept.run returns the actions flai accept emitted in its refusal's data
- T-4407 The flai reference and the dashboard design's channel section describe a refusal's actions and returned output
- T-4492 flai move's, release's, and upgrade's refusals carry Open the thread, Turn on push, Publish again, or Upgrade the template in their output
- T-4493 flai verify's, stream's, kluster's, and test's refusals carry Turn on the merge queue, Start the story, Deploy, or Save the schedule in their output
- T-4494 The preview's and the merge queue's refusals carry Accept, Close out, Enqueue, Deploy, Tick, or Resume in the output accept and queue read
- T-4495 The host API's own refusals for a flai other than serve and for the kluster carry Start the cluster or Turn on checks
- T-4496 Every host API write that runs a flai command returns the actions the command emitted in its refusal's data

## Notes

The epic's proposed story 3, split in two: this story is flai's side, and S-1036 draws the buttons. The inventory's row for `flai/internal/hostapi/writes_host.go` near line 529 is a log warning, not a refusal, so nothing here changes it.

### Planning

Revisited by planner-E-0043 on 2026-12-23 for TH-1582 group 2d, which the operator confirmed: this story takes rows B1–B3, B5–B14, B16–B24, B26, B27, B29, B30, B32, B88, B90, B91, and B95–B100, and is widened to the `flai/cmd` files, `flai/internal/preview/accept.go`, and the `flai/internal/mergequeue` refusals they name. Criterion 4 and tasks T-4492 to T-4496 were added for the rows it did not cover; the other criteria are as they were. The widening more than doubles the story, so the plan thread on E-0043 proposes splitting it.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/hostapi/writes_outcome.go`, `writes_methods.go`, and their tests (`writes_outcome_test.go`, `writes_test.go`) | Criterion 1. Layout: `notEnabled` and the host-wide variant in `methodsFrom`. |
| `flai/cmd/accept.go`, `accept_resolve.go`, `accept_remote.go`, `accept_markdown.go`, and their tests (`accept_markdown_test.go` is new) | Criterion 2, the CLI's half. Layout: the refusals the inventory names. S-1029 and S-1031 change `accept.go` too; a trial merge judges it. |
| `flai/internal/hostapi/writes_items.go`, `writes_items_test.go` | Criterion 2, the host API's half. Layout: `accept.run` and `accept.resolve` map exit 4 to `Refused`. |
| `flai/internal/hostapi/writes_describe.go`, `writes_describe_test.go` (new) | Criteria 3 and 4. Layout: `testResult`, `verifyResult`, and `verifyStored`, and the exit mapping every write that runs a command goes through. |
| `flai/cmd/move.go`, `release.go`, `upgrade.go`, `verify.go`, `stream.go`, `kluster.go`, `test.go`, and their tests | Declared by TH-1582 group 2d. Criterion 4: rows B12–B14, B16–B19, B21, and B22. `release.go` and `stream.go` have no test file of their own; `release_pending_test.go`, `release_moved_test.go`, `release_push_action_test.go`, and `stream_open_test.go` test the refusals named. S-1043 changes `verify.go` and `stream.go` too. |
| `flai/internal/preview/accept.go`, `flai/internal/mergequeue/state.go`, `land.go`, `eligible.go`, and their tests | Declared by TH-1582 group 2d. Criterion 4: rows B2, B88, B90, B91, and B95–B100. S-1046 changes `preview/accept.go`, `land.go`, and `eligible.go` too. |
| `flai/internal/hostapi/components.go`, `images.go`, `assistant.go`, `kluster.go`, and their tests | Layout, added. Criterion 4: rows B29, B30, and B32 are in these files, which group 2d gives this story though its list of files leaves them out. |
| `docs/users/flai-reference.md`, `design/system/flaiover-dashboard.md` | Criterion 5. |
| `design/system/flai-cli.md` | Co-change, 29%: flai accept's refusals are described there. |
| `docs/users/flai.md` | Co-change, 39%, raised from 31% by the widening: it quotes the refusals of `flai release`, `flai upgrade`, and `flai verify`. |

Not taken: `docs/users/flaiover.md` (19%), which S-1036 changes for what the operator sees, and `docs/operators/settings.md` (17%) and `docs/operators/index.md` (15%), since no setting changes and no shell row goes. Row B20 (`flai/cmd/task_done.go`) is the agent's own step (TH-1582 group 1), so that file is not taken. No folder touch.

Tasks in four layers: T-4403, T-4404, and T-4405; then T-4406, T-4492, T-4493, and T-4494, which reuse how T-4404 emits actions, and T-4495, which reuses T-4403's refusal data; then T-4496, which generalises T-4406 in the file T-4405 changes; then T-4407.

`after`: S-1031. This story reads its action type, which a refusal's data carries.

Figures:

- Forecast 3h30m, raised from `flai forecast`'s 46m and from the 1h45m it had before the widening. About thirty more refusals in seven commands, the preview, the merge queue, and four host API files, and a task that makes every write return its command's actions. That is about twice the first plan's work.
- Cost of delay: waiting for the epic's input on TH-1580.
- 2026-12-24T21:10:41Z: moved to validate: approved by alex at 2026-12-24T21:07:59Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2026-12-24T21:10:51Z: moved to in-progress: state job S-1035-20261224T211050Z on entering validate: the rebase stopped on conflicts in flai/internal/hostapi/contract_test.go: the rebase of story/S-1035 onto main stopped on conflicts in flai/internal/hostapi/contract_test.go, which flai aborted, so the branch is as it was; its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1035.state.log
- 2026-12-24T21:54:15Z: moved to validate: approved by alex at 2026-12-24T21:53:48Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
