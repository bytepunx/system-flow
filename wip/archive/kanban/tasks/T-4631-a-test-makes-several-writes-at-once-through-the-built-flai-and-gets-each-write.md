---
id: T-4631
type: task
nature: remediation
title: A test makes several writes at once through the built flai and gets each write's own answer
status: done
parent: S-1080
owner: alex
created: 2026-12-29T17:32:32Z
updated: 2026-12-29T23:27:37Z
transitions:
  - to: ready
    at: 2026-12-29T23:02:02Z
    by: agent-S-1080
  - to: in-progress
    at: 2026-12-29T23:02:02Z
    by: agent-S-1080
  - to: done
    at: 2026-12-29T23:12:17Z
    by: agent-S-1080
stream: S-1080
tags: [dashboard]
touches: [flaiover/src/lib/server/writes.test.ts, design/issues/I-0543-flaiover-s-writes-test-of-the-built-flai-fails-at-random-with-the-run-could-not.md]
usage:
  source: log
  seconds: 615
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 196
      output: 4502
      cache_read: 2943943
      cache_write: 42041
      cost: 1.0159
    - model: claude-sonnet-5-6
      input: 46
      output: 24131
      cache_read: 981250
      cache_write: 215775
      cost: 0.879
---
# T-4631 A test makes several writes at once through the built flai and gets each write's own answer

## Work

I-0543 is a refused move that answered "the run could not be recorded before acting" in place of the rule's own 400. It happened when several flai processes recorded their runs in one `serve/requests.json` at once. S-1079 fixes the cause. This task adds the test that shows the symptom, through the route the dashboard's writes take.

- In `flaiover/src/lib/server/writes.test.ts`, add a test to "writes through flai on a temp project". It starts many refused moves of `S-004` to `done` at once with `Promise.all`. Each one is a `flai hostapi` process, and all of them record in the one serve folder that the test file's configuration gives them.
- Expect every answer to be the rule's 400, "cannot go from in-progress to done". Place the test while `S-004` is still in progress, before the test that moves it back a column.
- Use the configuration `testing.ts` gives the file. Do not set `FLAI_CONFIG` to the main checkout's or to `~/.flai`.
- Show that the test finds the fault. Build flai from the commit before S-1079's change into the worktree's `bin/S-1080/`, and run the test with `FLAI_BIN` naming it. Raise the number of moves until that run fails each time, and keep the number as low as that allows.
- Change no code outside the test. If the test fails on the current flai, S-1079's fix is incomplete: record what it answered and ask on a thread on this story.

It waits for no other task of this story. The story waits for S-1079, whose lock and test configuration the test relies on.

## Done when

- The test passes with the current flai, in ten runs one after another.
- The same test fails with the flai built from before S-1079, with the message I-0543 records. The narrative holds the commit, the command, and the result.
- `flai test` passes on `flaiover/src/lib/server/writes.test.ts`.

## Notes
