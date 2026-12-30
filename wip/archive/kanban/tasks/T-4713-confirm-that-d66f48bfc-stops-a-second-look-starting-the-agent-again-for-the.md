---
id: T-4713
type: task
nature: remediation
title: Confirm that d66f48bfc stops a second look starting the agent again for the same send back, and close I-0577
status: done
parent: S-1093
owner: alex
created: 2026-12-30T12:49:11Z
updated: 2026-12-30T12:54:48Z
transitions:
  - to: ready
    at: 2026-12-30T12:51:49Z
    by: agent-S-1093
  - to: in-progress
    at: 2026-12-30T12:51:50Z
    by: agent-S-1093
  - to: done
    at: 2026-12-30T12:54:48Z
    by: agent-S-1093
stream: S-1093
tags: [flai]
touches: [design/issues/I-0577-testastorysentbackontheoperatorsreplygetsitsagentinitssessiononce-fails-in-a.md, design/issues/summary.md]
usage:
  source: log
  seconds: 178
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 13
      output: 3646
      cache_read: 1209525
      cache_write: 92637
      cost: 1.056
    - model: claude-sonnet-5-6
      input: 12
      output: 6390
      cache_read: 260361
      cache_write: 81478
      cost: 0.2937
  strategic:
    - kind: orchestrator
      seconds: 10
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 5
          output: 43
          cache_read: 159022
          cache_write: 36517
          cost: 0.2466
---
# T-4713 Confirm that d66f48bfc stops a second look starting the agent again for the same send back, and close I-0577

## Work

`d66f48bfc`, on main since S-1075, made `replyOnFinding` in `flai/internal/serve/agents_restart_test.go` wait until the reply's time has come. Before it, the helper dated the operator's reply one second ahead, and a stub run that ended within that second was started again.

1. Reproduce the failure. In the story's worktree, take the `time.Sleep(time.Until(at))` line out of `replyOnFinding`. From `flai/`, run `go test ./internal/serve -run 'TestAStorySentBack(OnTheOperatorsReplyGetsItsAgentInItsSessionOnce|FromTheLaneOnTheOperatorsReplyGetsItsAgentOnce)' -count=15`. Expect "a second look started the agent again for the same send back". Then put the line back with `git checkout -- internal/serve/agents_restart_test.go`.
2. Confirm the fix. Run the same command on the restored file, once as it is and once with `GOMAXPROCS=1`, which is how slow the `integration-changed` tier makes it.
3. When every repeat passes, close the issue with `flai issue close I-0577 --reason`. Say that `d66f48bfc` fixed it, that the cause was the helper's reply dated ahead and not flai, and how many repeats passed.
4. If a repeat fails on the restored file, do not close the issue. Record the failure with `flai issue bump I-0577`, find what is left of the race, add the files the fix changes to the touches of this task and the story, and fix it here if it is small. Otherwise ask on a thread on the story.

This task waits for no other task.

## Done when

- With the wait taken out, at least one of the two tests fails with the message above. The number of failures is recorded in this task's notes.
- With the wait in place, both tests pass in all 15 repeats, and in all 15 with `GOMAXPROCS=1`. The counts are recorded in this task's notes.
- `git status` shows no change to `flai/internal/serve/agents_restart_test.go`, unless step 4 changed it.
- I-0577 is closed with a reason naming `d66f48bfc`, and `design/issues/summary.md` no longer lists it.

## Notes

Run on 2026-12-30 at `332553f00`, each of the two tests 15 times, so 30 runs a row, through `scripts/no-git-identity.sh`. The wait was taken out with `go test -overlay`, so the file in the worktree was never edited.

| Run | Passed | Failed |
|-----|--------|--------|
| Without the wait | 3 | 27, each with "a second look started the agent again for the same send back" |
| With the wait | 30 | 0 |
| With the wait, `GOMAXPROCS=1` | 30 | 0 |
