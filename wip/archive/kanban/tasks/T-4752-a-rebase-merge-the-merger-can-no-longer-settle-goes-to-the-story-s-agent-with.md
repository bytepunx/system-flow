---
id: T-4752
type: task
nature: remediation
title: A rebase merge the merger can no longer settle goes to the story's agent, with the story kept in review, by an ADR
status: done
parent: S-1102
owner: alex
created: 2026-12-30T13:37:52Z
updated: 2026-12-31T12:12:39Z
transitions:
  - to: ready
    at: 2026-12-31T11:25:57Z
    by: agent-S-1102
  - to: in-progress
    at: 2026-12-31T11:25:58Z
    by: agent-S-1102
  - to: done
    at: 2026-12-31T12:12:39Z
    by: agent-S-1102
stream: S-1102
tags: [cli]
touches: [design/adrs/README.md, flai/internal/serve/mergestall.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/merger.go, flai/internal/serve/resolvejob.go, flai/internal/upgrade/rebase.go, flai/internal/upgrade/rebase_test.go, design/adrs/0428-a-rebase-stop-of-a-story-waiting-before-the-validating-lane-always-has-one-who.md]
usage:
  source: log
  seconds: 2801
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 237
      output: 32360
      cache_read: 2955579
      cache_write: 418490
      cost: 3.5595
    - model: claude-sonnet-5-6
      input: 44
      output: 23003
      cache_read: 1785352
      cache_write: 208932
      cost: 0.931
---
# T-4752 A rebase merge the merger can no longer settle goes to the story's agent, with the story kept in review, by an ADR

## Work

Settles I-0520's first case. Waits for no task.

- Write the ADR with `flai adr new`, refining ADR-0400 §3, §4, and §6 and ADR-0401 §3 and §4. It records what this task decides and the decisions two other tasks build. T-4754: a sync of a story in progress keeps the agent's edits when it aborts. T-4755: a close-out asked for while a rebase waits for the story's agent continues that rebase.
- In a new `flai/internal/serve/mergestall.go`, write one function that says whether an open rebase merge of a story waiting before the lane has stalled, and why. The watch and the job both read it. It has stalled when no merger run is live on it and either holds:
  - The `rebase-merge` host action is off. The operator cannot settle a block then either.
  - A pending file has a block with no recorded decision, and the merger's agent cannot be started, or its run for this round has ended with no conversation awaiting it.
- It has not stalled while the round waits its turn for a merger, while the budget state holds the merger's start, or while every pending block was left open on record for the operator and the action is on.
- In `mergerWatch.look`, ask a rebase and resolve, as `flai`, for each stalled merge, once per round, through `askRebaseContinuation`. Give it the reason to journal in place of "every file is approved". Do this while `rebase-merge` is off too, as `lookContinuations` runs.
- In `branchRebase.rebase`, when the rebase found waiting has a stalled merge, hand it to the story's agent in place of `handToMerger`. End the merge record, keep the files already approved as they are on disk, put git's conflict back in each pending one with `git checkout -m`, and leave the rebase waiting. `openRebaseStopped` then tells the agent. End the record in `flai/internal/upgrade/rebase.go` with an outcome that does not claim the rebase was aborted. `superseded` exists, and the dashboard knows it.
- When the agent cannot be started either, abort the rebase, finish the merge as aborted, and send the story back, so that its agent's next sync meets no open merge.

## Done when

- A test reproduces the first case: a merge recorded while the merger could run, then the action turned off. The next look asks the job, the story stays in review, no merge is open, the conflicts are back in the pending paths, and its agent has the thread `Rebase stopped: S-nnnn`. A `flai stream sync` after the paths are resolved and staged continues the rebase.
- Tests cover a merger run that ended failed, and one that ended with a block it recorded nothing for. Each is handed over once per round.
- Tests cover what is not stalled: a live merger run, a merger busy with another merge, a start the budget state holds, a block left open for the operator, and a conversation that awaits the merger.
- Tests cover the agent that cannot be started, where the story is sent back with no rebase waiting and no merge open.
- Tests cover a merge record that cannot be ended and a path git cannot put back. The log says so, and the story is sent back with the rebase aborted rather than left with no owner.
- The ADR is accepted and listed in `design/adrs/README.md`.
- `flai test` passes on the changed paths.

## Notes
