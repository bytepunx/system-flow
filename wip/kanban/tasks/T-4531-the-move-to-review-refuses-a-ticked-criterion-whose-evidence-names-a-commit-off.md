---
id: T-4531
type: task
nature: improvement
title: The move to review refuses a ticked criterion whose evidence names a commit off the branch or a file the branch no longer changes
status: done
parent: S-1064
owner: alex
created: 2026-12-24T17:21:37Z
updated: 2026-12-28T21:14:48Z
transitions:
  - to: ready
    at: 2026-12-28T20:31:35Z
    by: system-flow
  - to: in-progress
    at: 2026-12-28T20:31:36Z
    by: system-flow
  - to: done
    at: 2026-12-28T21:14:48Z
    by: agent-S-1064
stream: S-1064
tags: [cli]
touches: [flai/internal/verify/evidence.go, flai/internal/verify/evidence_test.go, flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/workitem/transition.go, flai/cmd/move.go, flai/cmd/move_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/items_write_test.go]
after: [T-4528]
usage:
  source: log
  seconds: 2592
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 332
      output: 37494
      cache_read: 6641816
      cache_write: 297910
      cost: 3.7447
---
# T-4531 The move to review refuses a ticked criterion whose evidence names a commit off the branch or a file the branch no longer changes

## Work

Criterion 3. It waits for T-4528, whose record it reads. It shares no path with T-4530 or T-4532, so the three run together.

- In a new `flai/internal/verify/evidence.go`, check each ticked criterion's evidence against the story's branch. Its commit must be the head or an ancestor of it. Each file it names must be one the branch still changes against main.
- Pass the check to the move as a callback in `MoveChecks` and `MoveOptions` (`flai/internal/workitem/transition.go`, `rules.go`), as `verify.RebaseCheck` is. Set it in `flai/cmd/move.go` and the MCP `item_move` handler (`flai/internal/mcpserver/server.go`). The `criteria-ticked` rule runs it on the move to review and refuses, naming each criterion to check again and why.
- A criterion the operator waived, or ticked with no evidence, is not checked.

## Done when

- Tests cover the success path: evidence at the head, and at an ancestor, passes. They also cover the failure paths, each refusing and naming the criterion:
  - a commit not on the branch
  - a file the branch no longer changes
  - a branch that cannot be read
- A waived criterion passes.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
