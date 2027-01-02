---
id: T-4953
type: task
nature: remediation
title: The race tier passes on the fix, and I-0634 is closed saying what fixed it
status: done
parent: S-1145
owner: alex
created: 2027-01-02T09:02:02Z
updated: 2027-01-02T09:42:08Z
transitions:
  - to: ready
    at: 2027-01-02T09:21:36Z
    by: agent-S-1145
  - to: in-progress
    at: 2027-01-02T09:21:37Z
    by: agent-S-1145
  - to: done
    at: 2027-01-02T09:42:08Z
    by: agent-S-1145
stream: S-1145
tags: [cli, tests]
touches: [design/issues/I-0634-flai-cmd-s-parallel-tests-share-slog-s-default-logger-so-a-warning-one-test.md, design/issues/summary.md]
after: [T-4952]
usage:
  source: log
  seconds: 1077
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 14
      output: 3852
      cache_read: 1497207
      cache_write: 83938
      cost: 1.048
---
# T-4953 The race tier passes on the fix, and I-0634 is closed saying what fixed it

## Work

It waits for T-4952, whose fix it runs the race detector on and whose commit the issue's closing reason names.

- Run the race tier on the committed fix, from the story's worktree: `scripts/flai.sh test race`. It is the whole Go suite under `-race` on every core, and it takes five minutes or more. No close-out and no lane runs it, so this run is the story's only look at the whole suite under the race detector.
- Look in its output for a data race on slog's default logger or on a test's stderr buffer. One of those means the fix is not complete: go back to T-4952's work before you close the issue.
- Record a race of another kind, or a failure that the main branch has too, in an issue of its own with `flai issue new` or `flai issue bump`. It does not hold this story.
- Close the issue with `flai issue close I-0634 --reason "<what fixed it>" --commit`, with the trailer `git.md` asks for. Never edit `summary.md` by hand: flai writes it.

## Done when

- The narrative records the race tier's run: the commit, how long it took, and its outcome.
- The run shows no data race on slog's default logger or on a test's stderr buffer. A failure from another cause is named in the narrative with its issue.
- I-0634 is closed, and its reason names the change in `flai/cmd/root.go` and the tests that hold it.
- `flai check --strict` is clean for the story.

## Notes
