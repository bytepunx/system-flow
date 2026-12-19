---
id: S-1013
type: story
nature: feature
title: The template and this repository's board gain the validating lane with a limit of 1, and the dashboard's board and review page show it
status: done
parent: E-0041
owner: alex
created: 2026-12-17T21:57:32Z
updated: 2026-12-19T04:31:23Z
transitions:
  - to: ready
    at: 2026-12-18T18:01:33Z
    by: alex
  - to: in-progress
    at: 2026-12-19T01:36:52Z
    by: agent-S-1013
  - to: review
    at: 2026-12-19T04:07:20Z
    by: agent-S-1013
  - to: done
    at: 2026-12-19T04:31:23Z
    by: alex
tags: [cli, dashboard, template]
topics: [workflow, acceptance, merge-queue, metrics]
touches: [design/workflows/board.md, template/root/design/workflows/board.md, template/root/wip/kanban/board.md.tmpl, template/CHANGELOG.md, docs/operators/runbooks/change-the-board.md, design/system/workflow.md, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, design/system/flaiover-dashboard.md, design/workflows/README.md, flai/internal/workflow/baseline/board.md, flai/internal/workflow/baseline_test.go, flai/cmd/lane_template_test.go, design/system/template.md, flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go, flai/internal/hostapi/board_rebase.go, flai/internal/hostapi/board_rebase_test.go, flai/internal/hostapi/lane.go, flai/internal/hostapi/lane_test.go, flai/internal/hostapi/hostapi.go, flaiover/src/lib/server/board.ts, flaiover/src/lib/server/lane.test.ts, flaiover/src/routes/board/board.svelte.test.ts, design/components/flaiover/src/lib/components/BoardCard.examples.json, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, docs/users/flaiover.md, docs/users/flai.md, flai/internal/check/check_workflow.go, flai/internal/check/workflow_test.go, flai/cmd/suites_e2e_test.go, flai/cmd/workflow_e2e_test.go, flai/internal/check/check_items.go, flai/internal/check/sequence_test.go, flai/internal/serve/suites_e2e_test.go, flai/internal/workflow/lane_test.go, flai/internal/workitem/boardview.go, design/conventions/work-management.md, template/root/design/conventions/work-management.md, flai/internal/workitem/board.go, flai/internal/workitem/boardview_test.go]
after: [S-1012, S-1009]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 9054
  priced_by: harness
  turns:
    - day: 2026-12-19
      ceremony: 7
      test_runs: 1
      hand_edits: 1
      work: 134
  subagents:
    - type: general-purpose
      runs: 10
      calls: 361
      cost: 19.5013
      last: 2026-12-19T03:09:55Z
  models:
    - model: claude-opus-5-5
      input: 6569
      output: 338080
      cache_read: 58859426
      cache_write: 2508057
      cost: 32.7444
  strategic:
    - kind: planner
      seconds: 713
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 70
          output: 34413
          cache_read: 3040516
          cache_write: 144264
          cost: 0.2103
        - model: claude-opus-5-5
          input: 86
          output: 37871
          cache_read: 10881002
          cache_write: 312787
          cost: 5.4363
    - kind: orchestrator
      seconds: 148
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 53
          output: 392
          cache_read: 2043485
          cache_write: 268340
          cost: 0.8486
forecast:
  duration: 3h
  delivery: 2026-12-19T04:59:00Z
  basis: "Its own forecast of 3h; 1st in the pull order with an in-progress limit of 2, with nothing ahead of it."
  by: flai
  at: 2026-12-19T01:36:35Z
finalized:
  by: alex
  at: 2026-12-18T18:01:22Z
---
# S-1013 The template and this repository's board gain the validating lane with a limit of 1, and the dashboard's board and review page show it

## Goal

A new project, and this one, have the lane: review, then validating with a limit of 1, then done. The operator changes the limit as for any lane, with `flai board limit validating <n>` or the lane menu. The dashboard shows which story is validating, which step its job is on, which stories are approved and waiting their turn, and why a story left the lane.

## Acceptance criteria

- [x] `template/root/design/workflows/board.md` and this repository's `design/workflows/board.md` have the lane as S-1008's ADR decides: a `validating` state of the `waiting` kind with `limit: true` after review, its `runs` (the slow suites and the cluster's steps; for this repository `integration` and `smoke` for stories whose paths select them, as the `when` on today's acceptance does), the `accept` transition leaving from it, and its `send-back` transition. The template's `wip/kanban/board.md` gives it the limit 1.
- [x] Whether flai's embedded baseline gains the lane is as the ADR decides. Either way, `flai upgrade` never changes a project's own file (ADR-0307 §4), and says once that the template's board gained the lane.
- [x] `flai check --strict` passes on the template and on this repository with the lane. `flai board limit validating 2` sets the limit, and the board, `board.get`, and the dashboard show it.
- [x] The dashboard's board shows the lane in place, with its limit, and on the card in it the job's current step (rebase, suites, cluster, landing). The review page shows whether a story is approved and its place in line, or what holds it, and for a story sent back from the lane, the cause and the log.
- [x] `docs/operators/runbooks/change-the-board.md` has a section on the lane: what it does, how to set its limit, what a limit above 1 trades away, and how to take it out again. `design/system/workflow.md` and `design/system/flaiover-dashboard.md` describe it as built.
- [x] The change to this repository's `design/workflows/board.md` is accepted by the operator alone (ADR-0301 §7). Before acceptance, the story's Notes record that S-1009's `rework` section has at least two whole weeks of figures from before the lane.

## Tasks
- T-4294 The template's board gains the validating lane with the limit 1, and flai's embedded baseline follows as S-1008's ADR decides
- T-4295 This repository's board gains the validating lane, running integration and smoke for the stories whose paths select them
- T-4296 flai upgrade names the states the template's board gained that the project's board lacks, once per change, and never writes the project's file
- T-4297 board.get gives a card in the validating lane its state job's current step: rebase, suites, cluster, or landing
- T-4298 board.get gives the validating lane's line: the approved stories in order, what holds each, and the last send-back out of the lane with its cause and log
- T-4299 The dashboard's board shows the validating lane in place with its limit, the card in it names its job's current step, and an approved review card shows its approval
- T-4300 The review page shows whether a story is approved and its place in the lane's line or what holds it, and the cause and log of a send-back out of the lane
- T-4301 The change-the-board runbook, workflow.md, flaiover-dashboard.md, and the users' guides describe the validating lane as built
- T-4308 flai check advises that the merge queue's keys do nothing while the workflow has the validating lane
- T-4309 work-management.md's rule on the overlapped notice names a story in progress, and a story waiting for the lane does nothing with it
- T-4310 flai board gives the validating lane the limit 1 when wip/kanban/board.md sets none, as flai serve does

## Notes

- The dashboard lays out a state a project adds without change (S-0756); what it lacks is the lane's job step and the approval line. `MergeQueue.svelte` already shows a queue's order and outcomes and may be what the review page reuses.
- `after`: S-1012, which runs the lane; S-1009, so that the baseline weeks exist before the board changes.

### Planning

Written by planner-S-1013 on 2026-12-18. The plan is summarised on the plan's thread on this story.

What the code holds today, read on 2026-12-18:

- `flai/internal/workflow/baseline_test.go`'s `TestBaselineIsTheTemplatesBoard` holds the template's board to flai's embedded baseline, byte for byte, and `design/system/template.md` says so twice. Whichever way S-1008's ADR decides the baseline, that test and the document change (T-4294).
- `flai board limit`, the host's `board.limit`, and `board.get` take any state with `limit: true` (S-0756). Criterion 3 needs tests of it, not code.
- `flai/internal/hostapi/board_rebase.go` gives a card only its state job's `rebase` step. The state job's step kinds are `rebase`, `suite`, and `kluster`, and there is no landing kind until S-1012 lands one. So the card's step is host API work (T-4297), not only the dashboard's.
- `board.get` carries the merge queue as `queue`, and nothing of a lane. The approvals, their order, and the lane's send-backs reach the dashboard through a new `lane` key (T-4298).
- `flai upgrade` says only that the template's baseline changed (`Describe` in `flai/internal/upgrade/upgrade.go`). Criterion 2's notice that the board gained the lane is T-4296.
- Line 8 of `design/workflows/README.md` says this repository's board is the template's, byte for byte. It has not been since its `when` keys.

Touches:

| Touch | Source | Why |
|-------|--------|-----|
| `design/workflows/board.md`, `template/root/design/workflows/board.md`, `template/root/wip/kanban/board.md.tmpl`, `template/CHANGELOG.md` | declared | Criterion 1, the two boards and the template's limit. |
| `docs/operators/runbooks/change-the-board.md`, `design/system/workflow.md`, `design/system/flaiover-dashboard.md` | declared | Criterion 5. |
| `flaiover/src/lib/components/Review.svelte`, `BoardCard.svelte`, `MergeQueue.svelte`, and their `.svelte.test.ts` | declared | Criterion 4. |
| `flaiover/src/routes/review` | declared | Kept as a folder, as the operator declared it. The review page may gain a file there that no task can name until S-1008's ADR says what the page offers. T-4300 names `flaiover/src/routes/review/[id]/+page.svelte`, and the story's claim replaces the folder with it (ADR-0096). |
| `flaiover/src/routes/review/[id]/+page.svelte` | layout | The page that wraps `Review.svelte`. |
| `flai/internal/workflow/baseline/board.md`, `baseline_test.go` | layout | Criterion 2, the baseline as the ADR decides, and the test that ties it to the template. |
| `flai/cmd/lane_template_test.go` | layout | Criterion 3 on the rendered template. |
| `design/system/template.md` | design | It says the template ships the baseline byte for byte. |
| `design/workflows/README.md` | layout | Its stale byte-for-byte line. |
| `flai/internal/upgrade/upgrade.go`, `upgrade_test.go` | layout | Criterion 2's notice. |
| `flai/internal/hostapi/board_rebase.go`, `board_rebase_test.go` | layout | Criterion 4's card step. |
| `flai/internal/hostapi/lane.go`, `lane_test.go`, `hostapi.go` | layout | Criterion 4's line, holds, and send-back on `board.get`. |
| `flaiover/src/lib/server/board.ts`, `flaiover/src/routes/board/board.svelte.test.ts`, `flaiover/src/lib/server/lane.test.ts` | layout | Criteria 3 and 4 on the board, against the built flai. |
| `design/components/flaiover/src/lib/components/BoardCard.examples.json`, `MergeQueue.examples.json` | layout | `components.examples` keeps them in step with the props. |
| `flaiover/src/lib/review.ts`, `review.test.ts` | layout | The review page's types beside the state job's. |
| `docs/users/flaiover.md` | co-change, 35% | What the operator sees on the board and the review page. |
| `docs/users/flai.md` | co-change, 41% | Its `flai board limit` paragraph lists the baseline's limited states. |

Left out of `flai touches suggest`'s list: `design/system/flai-cli.md` (39%), which S-1012 writes for the lane's pass and which no command of this story changes; `docs/operators/index.md` (18%); `design/system/strategic-agents.md`, the conventions, and `template/template.yaml`, since no role, rule, or template variable changes; `docs/users/flai-reference.md` and `docs/operators/settings.md`, since no flag or setting is added; and `flaiover/src/routes/board/+page.svelte`, which lays out an added state already (S-0756), so only its test is named.

`after`:

- S-1012: T-4297 reads the state job's steps and the landing it records; T-4298 reads the approvals it records and the send-backs it journals; T-4299 and T-4298 read S-1011's fixture `validating-board.md` with the `limit: true` and `runs` S-1012 gives it. S-1012 is itself after S-1008, whose ADR every task reads for the lane's shape, so S-1008 is reached through it and not named again.
- S-1009: criterion 6 reads its `rework` section in `flai stats --json`, and T-4295 records two whole weeks of it before the board changes.

`flai check` advises `wip.after-hub` on S-1009, named by S-1012, S-1013, and S-1014. This story reads its output, so it stands.

Tasks, in three layers:

1. T-4294 (the template's board and the baseline), T-4295 (this repository's board), T-4296 (the upgrade notice), T-4297 (the card's step on `board.get`), and T-4298 (the lane's line on `board.get`) wait for nothing and share no path.
2. T-4299 (the board's card and lane) reads T-4297's and T-4298's fields. T-4300 (the review page) reads T-4298's. The two share no path.
3. T-4301 (the runbook, the design, and the guides) describes what the first two layers built.

Topics: `merge-queue` was added, since T-4300 reuses the queue's view, and `metrics`, since criterion 6 reads S-1009's `rework` section.

Figures:

- Forecast: 3h, raised from `flai forecast`'s 1h23m (size 42). Eight tasks span four flai packages, two flaiover components with their server and tests, the template, and five documents. The close-out runs `template`, `integration`, `smoke`, and `flaiover`, about 17 minutes. S-1012, of like size, is forecast at 3h. Delivery is `flai forecast`'s 2026-12-19T04:58Z plus the 1h37m added.
- Cost of delay: no value yet. Neither S-1013 nor E-0041 has inputs, so `flai cod` cannot work one out. TH-1540 already asks the operator for an input on E-0041 and recommends `time_lost_per_cycle: 4h`, so no second question is asked here. Once the input is set, the value is written on the next plan.

### The weeks before the lane (criterion 6)

Read by agent-S-1013 on 2026-12-19, before this repository's board gained the lane, with the installed flai 1.128.0, `flai stats --json`, whose `rework` section reads the host's serve journal. Four whole weeks before the lane have figures, more than the two criterion 6 asks:

| Week | Landed | Revalidations | Send-backs | Job time |
|------|--------|---------------|------------|----------|
| 2026-W47 | 4 | 7 | 4, all `conflict` | 2107 s |
| 2026-W48 | 31 | 4 | 1, `conflict` | 2287 s |
| 2026-W49 | 13 | 0 | 0 | 0 s |
| 2026-W50 | 81 | 22 (18 by flai) | 2, `conflict` | 9725 s |

2026-W51, the week the lane goes in, is not whole yet. The tree's flai, run through `scripts/flai.sh` with `.flai-cache/config.json`, reads no serve journal, so it reports the landings and send-backs and no revalidations; S-1014 reads the figures with the host's flai.

### From S-1012

Written by agent-S-1012 on 2026-12-18 for T-4294 and T-4295:

- Do not copy ADR-0394 §1's outline line `{from: review, to: validating, types: [epic], rules: [children-closed, criteria-ticked]}`. An epic follows its last story into the lane while that story is still open, so `children-closed` there refuses the epic's follow, and with it the story's own move into the lane, as flai serve's pull or the operator's hand move. Every single-story epic would stick in review. S-1012 dropped the rule from that transition in the fixture `flai/internal/workflow/testdata/validating-board.md`; keep it on the move from validating to done.
- flai gives the lane the WIP limit 1 where `wip/kanban/board.md` gives none (`defaultLimits` in `flai/internal/workitem/board.go`, ADR-0394 choice 2), so the template's `board.md` setting 1 matches flai's default.
- A lane's state job can now end with the outcome `main moved` (`closeout.OutcomeMainMoved`, verdict `stopped`, or `passed` when main's move refused its landing): main moved by paths that overlap the story, so flai serve runs the entry again at main's new head, keeping the approval and sending nothing back (ADR-0394 choice 6). `flaiover/src/lib/review.ts` has no case for it yet, so the review page shows such a job as "Not sent back" or "Stayed". T-4297 and T-4300 should give it its own case, as `head moved` has. The serve journal has `lane.entered`, `lane.restarted`, `lane.landed`, `lane.returned`, `lane.sent_back` (detail `<story> job <job> cause=<cause> step=<step>: …`), and `lane.hold` for T-4298's line.
- Once a board has the lane, the orchestrator's start prompt still opens "The merge queue runs for this project" (the `{{if .Queue}}` block of `design/workflows/roles/orchestrator.md`, line 107, and `flai/internal/roles/baseline/orchestrator.md`). S-1012 sets `Queue` under the lane (`orchestratorEnqueues`), so the instruction to approve with `queue_add` is right, but the wording speaks of a queue and batches, and its "open no thread for a verify not at the branch's head" no longer holds: the orchestrator's approval is refused without a verify at the head (ADR-0397 §3). A role change for whichever story turns the lane on.
