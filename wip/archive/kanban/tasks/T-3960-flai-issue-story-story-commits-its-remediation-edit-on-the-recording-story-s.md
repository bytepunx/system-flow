---
id: T-3960
type: task
nature: improvement
title: flai issue story --story commits its Remediation edit on the recording story's branch, refusing during a rebase or a flai serve job in that worktree
status: done
parent: S-0933
owner: alex
created: 2026-12-11T05:01:08Z
updated: 2026-12-11T06:56:47Z
transitions:
  - to: ready
    at: 2026-12-11T06:42:57Z
    by: agent-S-0933
  - to: in-progress
    at: 2026-12-11T06:42:58Z
    by: agent-S-0933
  - to: done
    at: 2026-12-11T06:56:47Z
    by: agent-S-0933
stream: S-0933
tags: [flai]
touches: [flai/cmd/issue.go, flai/cmd/storycommit.go, flai/cmd/issue_test.go, flai/internal/mcpserver/issues.go, flai/internal/mcpserver/issues_test.go, docs/users/flai.md, docs/users/flai-reference.md, design/system/continuous-improvement.md, design/system/flai-cli.md, flai/internal/storygit/commit.go, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go]
usage:
  source: log
  seconds: 829
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1319
      output: 5590
      cache_read: 1655442
      cache_write: 51375
      cost: 0.8579
---
# T-3960 flai issue story --story commits its Remediation edit on the recording story's branch, refusing during a rebase or a flai serve job in that worktree

## Work

This is the fix I-0456 proposes. Today `newIssueStoryCmd`'s `Then` in `flai/cmd/issue.go` returns no paths when the issue came from another story's worktree (`src.Root != repo.Root`). As a result `issues.LinkStory`'s `## Remediation` line stays uncommitted in that worktree.

- With `--story`, commit the issue file and `design/issues/summary.md` (`issueWritten`) on the recording story's branch, in its worktree. Use the path `issue new --commit` takes, `beginStoryCommit` before the write and `commitForStory` after it (`flai/cmd/storycommit.go`), carrying the command's `--trailer`.
- Refuse before anything is written while a rebase is unfinished in that worktree (`beginStoryCommit` does this already) or while a flai serve job of that story runs there. For the job check, call `storygit.JobRefusal` with `own` from `FLAI_JOB`, as `flai task done` does. When the check goes in `beginStoryCommit`, `issue new`, `bump`, and `close --commit` get it too: say so in the help.
- Do the same for the MCP tool `issue_story` (`flai/internal/mcpserver/issues.go`), whose description says "Nothing is committed", or make it run the same code. Keep its description true.
- Update the long help, regenerate `docs/users/flai-reference.md` with `make flai-reference`, and update `docs/users/flai.md` § Record recurring friction and `design/system/continuous-improvement.md` § Cadence. Today the Cadence section says the issue is "that story's to commit".
- Tests in `flai/cmd/issue_test.go`: extend `TestIssueStoryWorktree` to assert one commit on the story branch holding the issue file and the summary, and a clean worktree. Add a refusal test for a rebase in progress and one for a running job, the latter modelled on `TestSyncRefusesWhileTheStorysCloseOutJobRuns` in `flai/cmd/stream_sync_test.go`. Each refusal test asserts that nothing was written.

It waits for no task: it is the cause I-0456 records.

## Done when

- `flai issue story I-nnnn --story S-nnnn` on an issue from S-nnnn's worktree leaves that worktree clean and adds one commit on `story/S-nnnn` with the issue file and `design/issues/summary.md`.
- It refuses, writing nothing, during an unfinished rebase or a running flai serve job in that worktree, and the tests cover both.
- The MCP tool `issue_story` behaves the same, or its description says exactly what it does.
- `TestReferenceIsCurrent` passes, and `flai test` passes on the changed paths.

## Notes
