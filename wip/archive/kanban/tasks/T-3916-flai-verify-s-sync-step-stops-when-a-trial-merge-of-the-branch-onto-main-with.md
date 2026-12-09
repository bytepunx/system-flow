---
id: T-3916
type: task
nature: remediation
title: flai verify's sync step stops when a trial merge of the branch onto main with the main checkout's pending wip would conflict
status: done
parent: S-0922
owner: alex
created: 2026-12-09T17:36:51Z
updated: 2026-12-09T22:56:57Z
transitions:
  - to: ready
    at: 2026-12-09T21:57:22Z
    by: agent-S-0922
  - to: in-progress
    at: 2026-12-09T21:57:22Z
    by: agent-S-0922
  - to: done
    at: 2026-12-09T22:50:35Z
    by: agent-S-0922
stream: S-0922
tags: [flai, verify, rebase]
touches: [flai/internal/storygit/trial.go, flai/internal/storygit/trial_test.go, flai/internal/verify/story.go, flai/internal/verify/story_pending_test.go]
after: [T-3913]
usage:
  source: log
  seconds: 3193
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 622
      output: 52863
      cache_read: 8634001
      cache_write: 718522
      cost: 6.5854
---
# T-3916 flai verify's sync step stops when a trial merge of the branch onto main with the main checkout's pending wip would conflict

## Work

Settle criterion 4. It waits for T-3913, so that a conflict its work item merge settles is not reported.

- In `flai/internal/storygit/trial.go`, add a helper that makes a commit of main with the main checkout's uncommitted files under `wip/` and the design folder laid over it, through a temporary index (`GIT_INDEX_FILE`, `read-tree`, `update-index`, `write-tree`, `commit-tree`), touching neither the main checkout's index nor its working tree, and trial-merges the story's branch against it with `TrialMerge`.
- Leave out of what it reports each path flai's rebase settles: the generated files, issue files, Go files, and the markdown the section merge takes, and a work item file T-3913's merge settles, judged from the three versions.
- In `flai/internal/verify/story.go`, have `storyRun.sync` run it after its check that the branch contains main, and stop the step on a conflict, naming the paths and that the next acceptance would send the story back, with the advice to run `flai stream sync` once the main checkout's pending files are committed, or to move the branch's change away from them.
- Where git is older than 2.38, or objects cannot be written (a read-only `.git` in a story's container, ADR-0246), skip the trial with a note rather than fail the step; say in this task's Notes which applies in a container.
- Tests: a branch appending to its story file's Notes against pending send-back lines that T-3913's merge settles passes; a branch whose change conflicts with a pending `wip/` file another way stops the step.

## Done when

- The tests above pass.
- `flai test flai/internal/storygit flai/internal/verify` passes.

## Notes
