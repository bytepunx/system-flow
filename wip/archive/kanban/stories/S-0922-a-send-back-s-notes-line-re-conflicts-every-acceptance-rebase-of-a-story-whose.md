---
id: S-0922
type: story
nature: remediation
title: A send-back's Notes line re-conflicts every acceptance rebase of a story whose branch appends to its Notes, sending it back forever
status: done
owner: alex
created: 2026-12-09T17:29:03Z
updated: 2026-12-09T23:15:06Z
transitions:
  - to: ready
    at: 2026-12-09T17:39:20Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-09T19:31:36Z
    by: agent-S-0922
  - to: review
    at: 2026-12-09T23:13:45Z
    by: agent-S-0922
  - to: done
    at: 2026-12-09T23:15:06Z
    by: orchestrator
tags: [flai, template, accept, send-back, rebase]
topics: [acceptance, stream-sync, flai-serve, git, conventions]
touches: [flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, flai/internal/storygit/itemmerge.go, flai/internal/storygit/itemmerge_test.go, flai/internal/storygit/conflicts.go, flai/internal/storygit/conflicts_test.go, flai/internal/storygit/trial.go, flai/internal/storygit/trial_test.go, flai/cmd/accept.go, flai/cmd/accept_conflict_test.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/mergequeue/batch.go, flai/internal/mergequeue/batch_test.go, flai/internal/verify/story.go, design/adrs, design/adrs/README.md, design/system/workflow.md, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md, flai/internal/verify/story_pending_test.go, design/system/metrics.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 13341
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 2
      work: 63
  models:
    - model: claude-opus-5-5
      input: 3826
      output: 325353
      cache_read: 53139460
      cache_write: 4422270
      cost: 40.531
  strategic:
    - kind: planner
      seconds: 476
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 104
          output: 38170
          cache_read: 5829499
          cache_write: 191550
          cost: 0.4003
        - model: claude-opus-5-5
          input: 84
          output: 33816
          cache_read: 6545864
          cache_write: 192800
          cost: 3.5282
    - kind: orchestrator
      seconds: 268
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 75
          output: 540
          cache_read: 3214403
          cache_write: 349896
          cost: 1.2094
        - model: claude-sonnet-5-5
          input: 6
          output: 60
          cache_read: 47163
          cache_write: 45443
          cost: 0.0782
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: orchestrator
    at: 2026-12-09T17:30:50Z
  value: 25
  by: planner-S-0922
  at: 2026-12-09T17:36:11Z
forecast:
  duration: 4h
  delivery: 2026-12-10T01:20:00Z
  basis: "Its own forecast of 4h; 1st in the pull order with an in-progress limit of 2, behind S-0921 and S-0923."
  by: flai
  at: 2026-12-09T18:21:17Z
finalized:
  by: orchestrator
  at: 2026-12-09T17:38:58Z
---
# S-0922 A send-back's Notes line re-conflicts every acceptance rebase of a story whose branch appends to its Notes, sending it back forever

## Goal

Stop acceptance from sending a story back again and again on a conflict in its own story file that only flai's writes cause. In signet on 2026-12-09, S-0079 was sent back 9 times (TH-0107..TH-0113 and two rounds before them, 14 conflicts in .flai-cache/conflicts.jsonl), each time on `wip/kanban/stories/S-0079-*.md` alone, until the operator rewrote the branch by hand.

The loop:

1. Each send-back appends a `- <ts>: moved to in-progress: the rebase of story/S-nnnn onto main stopped on conflicts in ...` line to the end of the story file's `## Notes`, in the main checkout's working copy.
2. That line is written *after* acceptance's `chore: [S-nnnn] commit the main checkout's wip and design before accepting` commit, so it stays uncommitted. The agent's `flai stream sync` rebases onto a main without it.
3. The story's branch had a commit that added a Notes section at the end of the file (after the previous send-back lines).
4. The next acceptance commits the new line onto main, and the rebase of that branch commit conflicts at the end of the file again. flai's automatic merge (issue files, ADR index, issue summary, shared markdown, Go files that only add declarations) does not settle a story file conflict, though one side is a line only flai writes.
5. flai serve resolved each send-back thread as soon as the story returned to review (TH-0113: 26 s later), with no count of repeats, so nothing escalated to the operator.

The story's agent recorded the cause as signet I-0060 on the first rounds but could only bump it, close out again and move to review.

## Acceptance criteria

- [x] A send-back no longer writes to a place in the story file that a story's branch may also edit at the same spot (for example a front-matter field, or the transition's own `reason`, instead of a line appended to the end of `## Notes`), or flai's acceptance merge settles a story-file conflict whose one side is only lines flai wrote, keeping both sides; with a test that rebases a branch appending to Notes across two send-backs and finds no conflict
- [x] What a send-back writes to the main checkout is committed before the story goes back to its agent, so `flai stream sync` rebases onto what the next acceptance will see; with a test
- [x] The same story sent back on a conflict in the same paths a second time without a new commit on main outside flai's own is escalated to the operator on its thread instead of resolved when it returns to review
- [x] `flai verify`'s sync step (or item_move to review) reports when a trial rebase of the branch onto main, with the main checkout's pending wip committed, would stop on conflicts, so a story that would be sent back again does not go to review

## Tasks
- T-3912 Reproduce the send-back loop as failing tests of a story file's rebase across two send-backs and of the uncommitted send-back line
- T-3913 A rebase settles a work item file whose one side adds only flai's move lines, keeping both sides
- T-3914 A send-back on a rebase conflict commits what it writes to the main checkout before the story goes back to its agent
- T-3915 A second send-back of a story on the same paths with no new commit on main outside flai's own escalates to the operator
- T-3916 flai verify's sync step stops when a trial merge of the branch onto main with the main checkout's pending wip would conflict
- T-3917 Record the work item merge, the committed send-back, the repeat escalation, and the verify trial in an ADR, the design, the convention, and the user docs

## Notes

Evidence from signet (2026-12-09): threads TH-0107..TH-0113, `.flai-cache/conflicts.jsonl` (14 S-0079 entries, `where: accept` and `where: sync` alternating), issue I-0060, the commits `chore: [S-0079] commit the main checkout's wip and design before accepting` at b70c791, 13f37d6, 47fb8de, 5819812, 3564610.

Workaround that broke the loop: rewrite the branch so its Notes section sits under `## Notes` rather than at the end of the file; `git merge-tree` of the branch against main plus the pending wip was then clean.

Criteria 1 and 2 are the remediation; 3 and 4 are the safeguard that would have stopped the loop at the second round.

### Planning

Where the loop lives today (the explorer's read of the main checkout):

- The Notes line is written by `Repo.Move` (`flai/internal/workitem/rules.go`, `appendNote`) for any move with a reason; acceptance reaches it through `sendBackUnsettled` in `flai/cmd/accept.go`, after `commitSharedBeforeMerge`, and returns before `commitAcceptance`, so nothing commits it. The rebase-and-resolve job (`flai/internal/serve/resolvejob.go`) and the merge queue (`flai/internal/mergequeue/batch.go`, `bisect.go`) send back on conflicts the same way.
- The rebase-stop merges are chosen by `ContinueOverResolved` and `resolvable` in `flai/internal/storygit/sync.go`; none takes a file under `wip/kanban`.
- `resolveAcceptSentBack` in `flai/internal/serve/agents_restart.go` resolves the send-back thread once the story is back in a waiting state, with no count; `storygit.AppendConflict` (`conflicts.go`) logs each conflict without main's head.
- `flai verify`'s sync step is `storyRun.sync` in `flai/internal/verify/story.go`; `storygit.TrialMerge` (`sync.go`) and the trial judge (`trial.go`) are the `git merge-tree` helpers to reuse.

Approach chosen for criterion 1: flai's rebase settles a work item file whose one side adds only flai's own move lines (`- <ts>: moved to <state>: <reason>`) and front-matter changes, keeping both sides, main's lines first, through the section merge (`storygit.MergeMarkdown`). It is the criterion's second option: it needs no schema change and settles the story files that already carry such lines. Moving the line into the transition instead would add a `reason` to `Transition` in the work item schema; the story's agent may take that option if the merge proves unsafe, and says why in its narrative.

Touches, and where each came from:

- `flai/internal/storygit/sync.go`, `sync_test.go`: design, the rebase-stop dispatcher (`resolvable`); co-change with `flai/cmd/accept.go` (`flai touches suggest`, 17%).
- `flai/internal/storygit/itemmerge.go`, `itemmerge_test.go`: layout, a new file beside `mdmerge.go` and `gomerge.go` for the work item merge.
- `flai/internal/storygit/conflicts.go`, `conflicts_test.go`: design, the conflict log the repeat check reads (criterion 3).
- `flai/internal/storygit/trial.go`, `trial_test.go`: design, the trial helpers criterion 4 reuses.
- `flai/cmd/accept.go`, `flai/cmd/accept_conflict_test.go`: declared by the goal (the send-back and its commit); layout, the existing send-back test.
- `flai/internal/sendback/sendback.go`, `sendback_test.go`: design, the send-back thread criteria 2 and 3 change.
- `flai/internal/serve/resolvejob.go`, `resolvejob_test.go`, `flai/internal/mergequeue/batch.go`, `bisect.go`, `batch_test.go`: layout, the other send-backs on a rebase conflict, which write the same uncommitted line.
- `flai/internal/serve/agents_restart.go`, `agents_restart_test.go`: design, the thread's resolution (criterion 3).
- `flai/internal/verify/story.go`, `story_test.go`: design, the sync step (criterion 4); co-change, `story_test.go` 19%.
- `design/adrs`, `design/adrs/README.md`: layout, the new ADR and its generated index. `design/adrs` is kept as a folder touch: the ADR's number and file name come from `flai adr new` only when the docs task runs, so no task can name it yet.
- `design/system/workflow.md` (§ What waits on an acceptance, § Branches and collisions), `design/system/strategic-agents.md` (§ Accepting a story), `design/system/flai-cli.md`, `docs/users/flai.md`: design and co-change (13%, 12%), where the send-back, the rebase merges, and `flai verify` are described.
- `design/conventions/strategic-agents.md`, `template/root/design/conventions/strategic-agents.md`, `template/CHANGELOG.md`: design, the orchestrator's step 5 says `flai serve` resolves the send-back thread once the story is back in review, which criterion 3 changes; this repository changes a baseline convention in `template/` in the same story.

Tags `flai` and `template` added: the story delivers to both components, as `flai check`'s `story.component-tag` asks.

Left out of `flai touches suggest`'s list: `docs/users/flai-reference.md` (27%) and `flai/internal/preview/accept.go` (19%), since no flag and no acceptance preview blocker changes; the story's agent adds them if a task changes one.

Figures:

- Forecast 4h, raised from flai's 12m, which counted four criteria and no touches. The story changes four mechanisms (the rebase merge, the send-back commit, the repeat escalation, the verify trial) and adds an ADR and a baseline convention change. S-0912, one rebase-stop fix with an ADR, was forecast 1h. Delivery 2026-12-10T07:00:00Z is flai's play-out of the pull order (02:51) moved by the 3h48m added, rounded up.
- Cost of delay 25 USD a week stands as `flai cod` gives it: 10m lost per weekly cycle at 150 USD an hour, from the input the orchestrator set on TH-1426 at the planner's recommendation.

No `after`: the story reads nothing another open story writes. S-0912 (issue merge), S-0916 (`flai/cmd/accept.go`), S-0902 (`flai/cmd/accept.go`), and S-0917 (`flai/internal/verify/story.go`) work in the same files; a trial merge judges any overlap.

### Accepted by the orchestrator

- Verified: 9203a521c1b39e7c9864c957d252edf15fbba157
- At: 2026-12-09T23:15:06Z

Verdict: pass at 9203a521c1b39e7c9864c957d252edf15fbba157; flai verify S-0922 --last passed every step at that head
- 1: flai/internal/storygit/itemmerge.go, flai/internal/storygit/itemmerge_test.go, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go
- 2: flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/cmd/accept.go, flai/cmd/accept_conflict_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/mergequeue/batch.go, flai/internal/mergequeue/batch_test.go
- 3: flai/internal/storygit/conflicts.go, flai/internal/storygit/conflicts_test.go, flai/internal/sendback/sendback.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/resolvejob.go
- 4: flai/internal/storygit/trial.go, flai/internal/storygit/trial_test.go, flai/internal/verify/story.go, flai/internal/verify/story_pending_test.go
