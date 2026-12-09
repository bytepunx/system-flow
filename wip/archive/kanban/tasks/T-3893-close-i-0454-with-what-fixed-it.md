---
id: T-3893
type: task
nature: improvement
title: Close I-0454 with what fixed it
status: done
parent: S-0914
owner: alex
created: 2026-12-09T05:08:17Z
updated: 2026-12-09T17:07:58Z
transitions:
  - to: ready
    at: 2026-12-09T16:06:01Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T17:07:52Z
    by: agent-S-0914
  - to: done
    at: 2026-12-09T17:07:58Z
    by: agent-S-0914
stream: S-0914
tags: [flai, issues]
touches: [design/issues/I-0454-flai-stream-sync-and-the-close-out-do-not-reinstall-a-worktree-s-dependencies.md, design/issues/summary.md]
after: [T-3886, T-3889]
usage:
  source: log
  seconds: 6
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 3
      output: 681
      cache_read: 305298
      cache_write: 7231
      cost: 0.1188
---
# T-3893 Close I-0454 with what fixed it

## Work

Run `flai issue close I-0454 --reason "<what fixed it>"` in the story's worktree. The reason names the ADR T-3882 wrote and says that `flai stream sync` and `flai task done`'s sync now run a sub-project's `projects[].install` in the worktree when the rebase brings in its install paths, so the close-out and the rebase and resolve job do too. It also says that a project gets this by declaring `install` on the sub-project whose dependencies changed, as I-0454's `keep` must.

Waits for T-3886, whose change fixes the cause, and T-3889, whose documents the reason may link.

## Done when

- I-0454 is closed with that reason, and `design/issues/summary.md` no longer lists it.
- `flai check --strict` passes.

## Notes

The story's second criterion.
