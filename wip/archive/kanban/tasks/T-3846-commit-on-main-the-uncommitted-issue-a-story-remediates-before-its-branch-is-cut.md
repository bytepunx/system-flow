---
id: T-3846
type: task
nature: feature
title: Commit on main the uncommitted issue a story remediates before its branch is cut
status: done
parent: S-0911
owner: alex
created: 2026-12-09T05:06:28Z
updated: 2026-12-09T15:25:15Z
transitions:
  - to: ready
    at: 2026-12-09T10:08:48Z
    by: agent-S-0911
  - to: in-progress
    at: 2026-12-09T10:08:48Z
    by: agent-S-0911
  - to: done
    at: 2026-12-09T15:25:15Z
    by: agent-S-0911
stream: S-0911
tags: [flai, issues, git]
touches: [flai/cmd/branch.go, flai/internal/storygit/open.go, flai/internal/storygit/open_test.go, flai/cmd/stream_open_test.go, flai/internal/issues/stories.go, flai/internal/issues/stories_test.go, flai/internal/storystart/start.go, flai/internal/serve/container.go]
after: [T-3844]
usage:
  source: log
  seconds: 1867
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 115
      output: 2841
      cache_read: 5121523
      cache_write: 245551
      cost: 1.8107
---
# T-3846 Commit on main the uncommitted issue a story remediates before its branch is cut

## Work

Build the fix at the root, as T-3844's ADR decides it; it waits for T-3844 because that ADR chooses between this task and the fix at the close. When `flai story start` or `flai stream open` opens a story's branch (`flai/cmd/branch.go`, `storygit.Open`), first find the issues the story remediates, those whose `## Remediation` names it (`issues.StoriesMade`), whose file the main checkout holds untracked or changed. Commit those files and `design/issues/summary.md` on main on their own, as the acceptance commits main's uncommitted design files (ADR-0248), then cut the branch, so the worktree holds the issue. Leave every other uncommitted file as it is. A failed commit warns and opens the branch as before.

Add a test that reproduces I-0427: an issue written and left untracked in the main checkout, a story made from it, the story started, and `flai issue close <id> --commit` in its worktree closing and committing the issue on the branch.

## Done when

- A story started from an issue the main checkout holds uncommitted has the issue file in its worktree, and `flai issue close --commit` there commits the close on its branch.
- The reproducing test fails before the change and passes after it.
- `flai test` passes on the changed paths.

## Notes
