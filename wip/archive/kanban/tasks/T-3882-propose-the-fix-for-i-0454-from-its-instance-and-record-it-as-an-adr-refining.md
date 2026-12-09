---
id: T-3882
type: task
nature: improvement
title: Propose the fix for I-0454 from its instance and record it as an ADR refining ADR-0185
status: done
parent: S-0914
owner: alex
created: 2026-12-09T05:07:43Z
updated: 2026-12-09T16:06:45Z
transitions:
  - to: ready
    at: 2026-12-09T16:06:00Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T16:06:02Z
    by: system-flow
  - to: done
    at: 2026-12-09T16:06:45Z
    by: agent-S-0914
stream: S-0914
tags: [flai, adr]
touches: [design/adrs/README.md, design/adrs/0354-flai-stream-sync-and-flai-task-done-s-sync-run-a-sub-project-s-install-command.md]
usage:
  source: log
  seconds: 43
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 18
      output: 3657
      cache_read: 1639656
      cache_write: 38835
      cost: 0.6382
---
# T-3882 Propose the fix for I-0454 from its instance and record it as an ADR refining ADR-0185

## Work

The story's goal asks for a fix proposed from I-0454's instance before it is built. Write an ADR with the next free number that refines [ADR-0185](../../../design/adrs/0185-flai-accept-runs-a-sub-project-s-install-command-in-the-main-checkout-when-the.md), and add it to `design/adrs/README.md` with `flai adr new`. The proposal, as the story's `### Planning` states it:

- After a clean rebase, `flai stream sync` runs, in the story's worktree, each sub-project's `projects[].install` command whose `install.paths` match a path the rebase brought in from main: the paths between the old merge base and the commit it rebased onto. It runs them once each, in sub-project order, after the lint fix and before the trial merge. It reads the manifest the rebased worktree holds.
- A resumed rebase (ADR-0294) does the same against the commit it was onto. A rebase that brings in no matching path runs nothing. When the old merge base cannot be read, it runs nothing and says so.
- A failed install, or one that cannot start, is warned of with its exit and last lines and named in the text output with the command to run by hand. It never stops the sync, since the rebase is done. `--json` lists each run under `installs`, as `flai accept --json` does.
- `flai task done`'s sync step does the same. The close-out and the rebase and resolve job run `flai stream sync`, so they get it too. `flai accept`'s own rebase and the merge queue's batch run no install in the story's worktree, since the worktree is removed after.
- A project with no `install` on a sub-project gets nothing new. I-0454's project must declare one for its `keep` sub-project.

Name the alternatives set aside and why: a reinstall at every sync, a tier that installs for itself (S-0482's way, one project at a time), an install at `flai story start`, and stopping the sync on a failed install. Add the ADR's file to this task's and the story's touches with `flai touches` once it has a number.

## Done when

- The ADR is accepted, linked from `design/adrs/README.md`, and states the rule above, or the rule the operator chose on the plan thread.
- The ADR's file is in this task's and the story's touches.
- `flai check --strict` and the markdown lint pass.

## Notes

First layer: every other task builds on the rule this ADR fixes.
