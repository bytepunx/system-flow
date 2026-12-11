---
id: T-3943
type: task
nature: remediation
title: Compare a publish's worktrees with the resolved temp path
status: done
parent: S-0928
owner: alex
created: 2026-12-11T01:04:42Z
updated: 2026-12-11T01:11:08Z
transitions:
  - to: ready
    at: 2026-12-11T01:04:59Z
    by: agent-S-0928
  - to: in-progress
    at: 2026-12-11T01:04:59Z
    by: agent-S-0928
  - to: done
    at: 2026-12-11T01:11:08Z
    by: agent-S-0928
stream: S-0928
tags: []
touches: [flai/internal/mcpserver/orchestrate_test.go]
usage:
  source: log
  seconds: 369
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 3
      output: 890
      cache_read: 401305
      cache_write: 10978
      cost: 0.1859
---
# T-3943 Compare a publish's worktrees with the resolved temp path

## Work

`TestReleasePublishMakesNoStoryTaskBranchOrWorktree` looks for the worktree at the root's resolved path, as git prints it. Waits for nothing: it changes one test file no other task touches.

## Done when

- The test passes with `TMPDIR` a symlink to a folder, and without one.

## Notes
