---
id: T-3913
type: task
nature: remediation
title: A rebase settles a work item file whose one side adds only flai's move lines, keeping both sides
status: done
parent: S-0922
owner: alex
created: 2026-12-09T17:36:28Z
updated: 2026-12-09T20:47:03Z
transitions:
  - to: ready
    at: 2026-12-09T20:11:52Z
    by: agent-S-0922
  - to: in-progress
    at: 2026-12-09T20:11:52Z
    by: agent-S-0922
  - to: done
    at: 2026-12-09T20:47:03Z
    by: agent-S-0922
stream: S-0922
tags: [flai, rebase]
touches: [flai/internal/storygit/itemmerge.go, flai/internal/storygit/itemmerge_test.go, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go]
after: [T-3912]
usage:
  source: log
  seconds: 2111
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 472
      output: 40126
      cache_read: 6553697
      cache_write: 545399
      cost: 4.9987
---
# T-3913 A rebase settles a work item file whose one side adds only flai's move lines, keeping both sides

## Work

Settle criterion 1 in every rebase flai runs. It waits for T-3912, whose `sync_test.go` test it turns green and whose Notes say which part of the story file stops.

- Add `flai/internal/storygit/itemmerge.go` with a merge of a work item file (`wip/kanban/stories`, `tasks`, `epics`) from a stop's three stages: when one side's change against the base is only lines of the form `- <ts>: moved to <state>: <reason>`, which `Repo.Move` appends, and front matter keys, merge the file with `MergeMarkdown`, keeping both sides, main's lines first. Refuse, as today, any other conflict, so an agent's own edit that meets another edit still stops.
- In `flai/internal/storygit/sync.go`, have `resolvable` (or `ContinueOverResolved`) take such a work item file, so `flai stream sync`, `flai task done`'s sync, `flai accept`, the rebase and resolve job, and the merge queue's batch settle it alike. Leave it reported by the trial merge, as ADR-0326 leaves a Go file.
- Unit tests in `itemmerge_test.go`: flai's lines on one side and an agent's section on the other merge; two agents' edits at one place refuse; front matter both sides changed merges by key.
- Remove T-3912's skip in `sync_test.go`.
- If the merge proves unsafe, take the criterion's other option (a `reason` on the transition, with no Notes line for a send-back) and say why in this task's Notes before going on.

## Done when

- T-3912's rebase test passes without its skip: the branch's section and both send-back lines are in the rebased file.
- `flai test flai/internal/storygit` passes.

## Notes
