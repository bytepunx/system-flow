---
id: T-4630
type: task
nature: improvement
title: Time the lane's integration command at four cores on the story's branch, record it beside the one-core median, and close I-0505 and I-0560
status: done
parent: S-1078
owner: alex
created: 2026-12-29T17:30:31Z
updated: 2026-12-29T20:10:23Z
transitions:
  - to: ready
    at: 2026-12-29T20:04:22Z
    by: agent-S-1078
  - to: in-progress
    at: 2026-12-29T20:04:22Z
    by: agent-S-1078
  - to: done
    at: 2026-12-29T20:10:23Z
    by: agent-S-1078
stream: S-1078
tags: [cli]
touches: [design/issues/I-0505-flai-test-runs-a-package-s-real-git-tests-only-through-the-whole-integration.md, design/issues/I-0560-flai-test-on-a-story-s-paths-passes-a-git-backed-test-that-only-the-close-out-s.md, design/issues/summary.md]
after: [T-4628]
usage:
  source: log
  seconds: 361
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 124
      output: 4751
      cache_read: 1214992
      cache_write: 31796
      cost: 0.5929
---
# T-4630 Time the lane's integration command at four cores on the story's branch, record it beside the one-core median, and close I-0505 and I-0560

## Work

It waits for the manifest and the board, since it times what they run.

- In the worktree, run the command the lane's state job runs, `flai verify S-1078 --suite integration --all`, and the scoped tier through `flai test --suite integration-changed` on one small package and on the story's own paths.
- Record in the narrative's `## Decisions` the whole run at four cores, the scoped runs, and the one-core medians before: 15.9 minutes over 145 close-out runs, and 19.8 minutes over 13 lane runs, between 15 and 29 December. A run with `--suite` writes no verify report, so the lane's own times are the `integration` steps in `.flai-cache/verify/jobs/S-nnnn.state.json`. Say so, so that the operator can judge the trial there.
- Show that a real-git test fails in the scoped run: break one in `flai/internal/taskdone`, run `flai test --suite integration-changed flai/internal/taskdone`, and put it back.
- Close both issues with `flai issue close <id> --reason "<text>" --commit`, the reason naming that command.
- If a test fails only from load at four cores, as I-0246, I-0248, I-0267, and I-0317 record, add an occurrence with `flai issue bump`. Going back to one core is the operator's decision.

## Done when

- The narrative holds the four-core time, the scoped times, and the one-core medians, each from a run observed.
- I-0505 and I-0560 are closed, and `design/issues/summary.md` lists neither.

## Notes

The lane runs this story only after its move to review, so the time before review is that of the lane's own command, run by hand.
