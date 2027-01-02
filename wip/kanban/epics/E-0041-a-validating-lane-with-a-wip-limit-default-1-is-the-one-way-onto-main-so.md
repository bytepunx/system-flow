---
id: E-0041
type: epic
nature: improvement
title: A validating lane with a WIP limit, default 1, is the one way onto main, so stories waiting for acceptance are no longer rebased and re-verified each time another lands
status: in-progress
owner: alex
created: 2026-12-17T21:55:48Z
updated: 2026-12-18T05:13:50Z
transitions:
  - to: ready
    at: 2026-12-18T00:26:42Z
    by: alex
  - to: in-progress
    at: 2026-12-18T00:26:48Z
    by: agent-S-1008
tags: [cli, dashboard, template]
topics: [workflow, merge-queue, metrics, acceptance]
touches: [flai/internal/serve, flai/internal/mergequeue, flai/internal/workflow, flai/internal/metrics, design/workflows/board.md, template/root/design/workflows/board.md, design/system/workflow.md, design/system/metrics.md, flaiover/src/lib/viz]
usage:
  source: sum
  seconds: 46589
  priced_by: harness
  turns:
    - day: 2026-12-18
      ceremony: 16
      test_runs: 1
      hand_edits: 5
      work: 309
    - day: 2026-12-19
      ceremony: 11
      test_runs: 1
      hand_edits: 3
      work: 183
    - day: 2026-12-21
      work: 5
  subagents:
    - type: fork
      runs: 4
      calls: 155
      cost: 13.3688
      last: 2026-12-18T18:56:36Z
    - type: general-purpose
      runs: 26
      calls: 1150
      cost: 95.0289
      last: 2026-12-19T03:09:55Z
  models:
    - model: claude-opus-5-5
      input: 25281
      output: 1452379
      cache_read: 283111540
      cache_write: 15645716
      cost: 173.8621
  strategic:
    - kind: planner
      seconds: 3883
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 202
          output: 104325
          cache_read: 9002206
          cache_write: 557131
          cost: 0.687
        - model: claude-opus-5-5
          input: 630
          output: 241828
          cache_read: 72157411
          cache_write: 2118081
          cost: 36.2151
    - kind: orchestrator
      seconds: 1837
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 524
          output: 3863
          cache_read: 18367898
          cache_write: 2501613
          cost: 7.6517
        - model: claude-opus-5-6
          input: 27
          output: 180
          cache_read: 1214089
          cache_write: 212544
          cost: 1.8226
        - model: claude-sonnet-5-5
          input: 14
          output: 1789
          cache_read: 134035
          cache_write: 82348
          cost: 0.184
        - model: claude-sonnet-5-6
          input: 7
          output: 58
          cache_read: 139140
          cache_write: 55484
          cost: 0.0961
cost_of_delay:
  inputs:
    time_lost_per_cycle: 4h
    by: alex
    at: 2026-12-18T05:13:50Z
---
# E-0041 A validating lane with a WIP limit, default 1, is the one way onto main, so stories waiting for acceptance are no longer rebased and re-verified each time another lands

## Outcome

Getting a story onto main is a deliberate constraint the board shows, rather than a race between stories in review. A story leaves review only into **validating**: a lane of the `waiting` kind, after review and before done, with its own WIP limit, configurable and 1 by default. On entering it, the story's branch is rebased onto main, the slow suites and the cluster run, and the story lands as soon as they pass. Stories waiting in review are never rebased or re-verified while they wait. Each one is brought up to date once, when its turn in validating comes.

When this epic is done:

1. **An ADR settles the lane** (the first story): its place after review, its kind, its limit and default, what approves a story for it, how it relates to the merge queue and the `merge-queue` host action, which moves of main restart a validation and which do not, and where a story that fails validation goes.
2. **Rework is measured, before and after.** `flai stats` and the dashboard's Charts report, per week, every rework that validation causes: each rebase and re-verification of a story already waiting for acceptance, each send-back out of the state the acceptance leaves from by its cause, the agent time from a send-back to the story's return, and the job time spent. The same definitions apply to today's board, so the weeks before the lane are the baseline. This story lands before the lane does, so that the baseline is recorded.
3. **The auto-resolve trigger matches the acceptance's gate.** flai serve asks for a rebase and resolve only when main brought in paths that `verify_behind_main` would count. This is worth doing whatever the lane decides.
4. **flai reads the lane by its role, not by the name `review`.** Every pass that rebases, resolves, sends back, or wakes the orchestrator over "the story in review" reads the state the acceptance leaves from, and stories in a waiting state before it are left alone.
5. **flai serve runs the lane.** Within the lane's limit and in pull order, it moves the next approved story from review into validating, rebases it, runs the state's `runs`, and lands it when they pass. A failure sends the story back to its agent. Main moving by commits that cannot affect the story does not restart the validation.
6. **The template and this repository have the lane**, with limit 1, the change-the-board runbook and `design/system/workflow.md` describe it, and the dashboard's board and review page show it.
7. **An experiment judges it.** It compares the weeks before and after with item 2's figures: re-verifications per story landed, stories rebased three or more times, send-backs out of validation by cause, rework time, the review-to-done p85, and throughput. Its results document recommends adopting, adapting, or dropping the lane.

## Stories
- S-1008 An ADR settles the validating lane: its place after review, its limit, what approves a story into it, and how it relates to the merge queue
- S-1009 flai stats and the Charts page report per week every rework of a story waiting for acceptance: each rebase and re-verification, each send-back by cause, and the time it cost
- S-1010 flai serve asks for a story's rebase and resolve only when main brought in paths the acceptance's verify_behind_main would count
- S-1011 flai reads the state the acceptance leaves from by its role, not the name review, and leaves stories in a waiting state before it alone
- S-1012 flai serve runs the validating lane: it pulls the next approved story into it within its limit, rebases and verifies it once, and lands it on a pass
- S-1013 The template and this repository's board gain the validating lane with a limit of 1, and the dashboard's board and review page show it
- S-1014 Compare rework, lead time, and throughput in the weeks before and after the validating lane, and recommend keeping, changing, or dropping it

## Notes

### Why

The evidence was gathered on 2026-12-17 from the serve journal (`~/.flai/serve/journal.jsonl`), `main`'s history, and `wip/threads`:

- Between 2026-11-20 and 2026-12-17, 167 stories were accepted, and flai serve ran 232 close-out and rebase-and-resolve jobs for 165 stories. 14 stories needed three or more: S-0905 had 8, S-0940 and S-0811 had 7, and S-0950 had 5.
- **Starvation.** On 2026-12-11, from 06:19 to 08:56, S-0940 (which changes `flai/`, so its close-out runs `integration` and `smoke`) was rebased and re-verified six times, at 11 to 40 minutes each. Seven faster stories were accepted past it meanwhile: S-0932, S-0937, S-0934, S-0938, S-0933, S-0936, and S-0939. S-0933's close-out took 26 seconds. Each time S-0940's job finished, main had moved again.
- **The trigger is broader than the acceptance's gate.** `flai/internal/serve/autoresolve.go` (S-0867) asks for a rebase and resolve whenever main gains any commit outside `wip/`, including digest entries and issue files. The acceptance's `verify_behind_main` counts only main's paths that overlap the story's change, and leaves out `design/digest/`, `design/analysis/`, and `design/issues/` (ADR-0303, ADR-0342 §4). Several of S-0940's rebases were asked for over digest entries alone.
- **Real conflicts are now rare.** Acceptance send-back threads dropped from 18 in 2026-W46 to 7, 1, 0, and 2 in W47 to W50, thanks to the section merge and the Go merge (ADR-0287, ADR-0314, ADR-0326). What is left is mostly re-verification and waiting, not agents redoing work.
- **The merge queue already serialises the landing** (ADR-0173, ADR-0176), but it is off for this project: the operator turned the `merge-queue` host action off on 2026-11-02 and again on 2026-11-16, with no reason recorded. While it was on, it landed about 80 stories, and 4 batches sent a story back. It is also invisible on the board.

### Why after review, not before it

A WIP-1 lane stops the rebasing only if it is the last stop before main, the state the acceptance leaves from. Between in-progress and review it would add a column and leave the churn as it is: validated stories would still queue in review, and each acceptance would make the rest stale. It would also hold agents' hand-off to one at a time, behind a close-out that takes about 13 minutes for a story that changes `flai/`.

The operator asked for this epic on 2026-12-17, with every rework out of the validate step measured so that its effect can be judged.
- 2026-12-18T00:26:42Z: moved to ready: follows S-1008, which moved to ready
- 2026-12-18T00:26:48Z: moved to in-progress: follows S-1008, which moved to in-progress
