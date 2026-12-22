---
id: T-4356
type: task
nature: feature
title: Refuse the move to review while the story's branch has not rebased onto main
status: done
parent: S-1027
owner: alex
created: 2026-12-22T12:40:39Z
updated: 2026-12-22T13:48:42Z
transitions:
  - to: ready
    at: 2026-12-22T12:40:59Z
    by: agent-S-1027
  - to: in-progress
    at: 2026-12-22T12:40:59Z
    by: agent-S-1027
  - to: done
    at: 2026-12-22T13:48:04Z
    by: agent-S-1027
stream: S-1027
tags: []
touches: [flai/internal/workflow/rules.go, flai/internal/workflow/rules_test.go, flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/workitem/transition.go, flai/cmd/move.go, flai/internal/mcpserver/server.go, flai/internal/workflow/baseline/board.md, template/root/design/workflows/board.md, design/system/workflow.md, flai/internal/serve/lane_land.go, flai/internal/serve/lane_land_test.go, docs/operators/runbooks/change-the-board.md, flai/cmd/accept_conflict_test.go, flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/internal/workflow/baseline_test.go, docs/users/flai.md, flai/cmd/accept_test.go]
usage:
  source: log
  seconds: 4025
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1230
      output: 78138
      cache_read: 16382946
      cache_write: 581592
      cost: 8.0565
    - model: claude-sonnet-5-5
      input: 22
      output: 6079
      cache_read: 457531
      cache_write: 87825
      cost: 0.3261
---
# T-4356 Refuse the move to review while the story's branch has not rebased onto main

## Work

S-1027 criterion 1: a story does not reach `review` unless its branch rebased onto main cleanly. Today the move from in-progress to review only warns, through the warn-level `verified` rule, when the last `flai verify`'s sync step failed. No rule checks the rebase itself.

- Add a workflow rule, `rebased`, to the rule vocabulary in `flai/internal/workflow/rules.go`. It applies to stories, and its default severity is error. Implement its check in `flai/internal/workitem/rules.go`, modelled on `kluster-verified`: the check is passed in by the caller, so workitem does no git I/O, and with no check passed the rule says nothing, as `TransitionAll` passes none. The check refuses when the story's branch lacks a commit of main, passing over commits on main that change only folders flai writes (`wip/` and the design folder's `digest/`, `analysis/`, and `issues/`) that the branch does not change, as the verify sync step does (ADR-0135, ADR-0342; reuse `flai/internal/verify/story.go`'s behind and rebase logic rather than copying it). It also refuses when a rebase is unfinished in the story's worktree. A story with no branch, such as one in a project that is not a git repository, passes. The refusal names what to do: run `flai stream sync S-nnnn`, resolve what it lists, and move again.
- Pass the check from `flai move` (`flai/cmd/move.go`) and the MCP `item_move` (`flai/internal/mcpserver/server.go`), wherever they pass the kluster check today.
- Add `rebased` to the in-progress→review transition of the baseline (`flai/internal/workflow/baseline/board.md`), the template's board (`template/root/design/workflows/board.md`), and this repository's (`design/workflows/board.md`), with a sentence in each body saying what it refuses. Update `design/system/workflow.md` where it lists the move to review's rules.
- Check `flai/internal/serve/lane_land.go` `laneReturn`. When `flai accept --lane` refuses because a rebase stopped on conflicts, it has already sent the story back to in-progress (`flai/cmd/accept.go` `sendBackUnsettled`, exit 4). `laneReturn` then moves the item it read before the accept to review. Make sure a story that accept sent back is never returned to review. Read the story again, and return it only while it is still in the lane. Prove it with a test.

It waits for no other task.

## Done when

- A behaviour test shows the move to review refused for a story whose branch lacks main's code commits, allowed when main's extra commits change only `wip/` paths, refused while a rebase is unfinished, and allowed once the branch contains main.
- The baseline, template, and repository boards name `rebased` on the move to review, and the baseline and workflow tests pass.
- A lane test shows a landing whose accept sent the story back leaves it in in-progress, not review.
- `flai test` on the changed paths passes.

## Notes
