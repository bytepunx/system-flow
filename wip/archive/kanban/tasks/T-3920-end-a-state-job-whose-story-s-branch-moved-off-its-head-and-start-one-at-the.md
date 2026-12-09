---
id: T-3920
type: task
nature: remediation
title: End a state job whose story's branch moved off its head, and start one at the new head
status: done
parent: S-0923
owner: alex
created: 2026-12-09T18:11:02Z
updated: 2026-12-09T19:08:49Z
transitions:
  - to: ready
    at: 2026-12-09T18:44:20Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T18:44:20Z
    by: system-flow
  - to: done
    at: 2026-12-09T19:08:49Z
    by: agent-S-0923
stream: S-0923
tags: [serve, kluster, close-out, flai]
touches: [flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/closeout/closeout.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_awaited.go]
after: [T-3918]
usage:
  source: log
  seconds: 1469
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1014
      output: 42201
      cache_read: 7015483
      cache_write: 401813
      cost: 4.5444
---
# T-3920 End a state job whose story's branch moved off its head, and start one at the new head

## Work

Criterion 2. `awaitKluster` in `flai/internal/serve/statejob.go` fixes the head once, with `p.head(j.worktree)`. It then polls `klusterSaid`, which passes only on a record at that head. When the story's branch is rewritten, `lookReview` in `kluster.go` deploys the new head, and the job waits until the 2-hour job limit or until the story leaves review.

At each poll, read the branch's head. When the new head does not contain the job's head (`git merge-base --is-ancestor`), end the step and the job. Use an outcome of its own, such as `moved`, with a reason naming both heads: "story/S-nnnn moved from <old> to <new>, which does not contain it; a state job starts at the new head". Send nothing back and open no thread: the story stays in review. Clear the waits-on field T-3918 writes.

Make `lookStates` start a new state job at the new head for a story still in review whose last state job ended `moved`. It must not wait for the story to enter review again. Check what `klusterSaid` does when the new head does contain the old one (a fast-forward). If no deploy at the old head can be recorded there either, treat that case the same way and say so in the narrative.

Waits for T-3918, which changes the same file and writes the field this task clears.

## Done when

- `statejob_test.go` has the criterion's test: a state job waiting for its deploy, whose branch is rewritten to a head that does not contain it, ends saying so. A new state job starts at the new head and passes once the kluster record names the new head.
- `flai test` passes on the changed paths.

## Notes

Layer 2, beside T-3919 and T-3922, with no path in common.
