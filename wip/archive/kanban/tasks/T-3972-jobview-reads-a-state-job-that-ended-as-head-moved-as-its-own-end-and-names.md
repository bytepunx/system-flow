---
id: T-3972
type: task
nature: remediation
title: jobView reads a state job that ended as head moved as its own end, and names what a running job waits on, with tests
status: done
parent: S-0938
owner: alex
created: 2026-12-11T05:18:58Z
updated: 2026-12-11T07:13:43Z
transitions:
  - to: ready
    at: 2026-12-11T07:00:09Z
    by: agent-S-0938
  - to: in-progress
    at: 2026-12-11T07:00:10Z
    by: agent-S-0938
  - to: done
    at: 2026-12-11T07:13:43Z
    by: agent-S-0938
stream: S-0938
tags: [dashboard]
touches: [flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts]
usage:
  source: log
  seconds: 813
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 5
      output: 1781
      cache_read: 659644
      cache_write: 28990
      cost: 0.3995
---
# T-3972 jobView reads a state job that ended as head moved as its own end, and names what a running job waits on, with tests

## Work

This is the cause I-0459 records, in `flaiover/src/lib/review.ts`. A state job whose story's branch moved off its head ends with the verdict `stopped`, `stopped_at` its cluster step, and the outcome `head moved` (`closeout.OutcomeMoved`, ADR-0358 §3). Its `reason` says from which head to which, and that flai moved nothing. Today `stateEndOf` reads any verdict other than `passed` as `Not sent back: <stopped_at> failed`, in `danger`. Nothing failed, and the verify pass already runs a new state job at the new head.

- Add `waits_on` to `ResolveJob`, typed as `closeout.JobWait` serialises it: `kind` (`kluster deploy` or `kluster checks`), `story`, `commit`, `since`, and `held`, which is optional.
- Add a `JobEndKind`, such as `head-moved`. In `stateEndOf`, after `interrupted` and before the `verdict !== 'passed'` branch, read `job.outcome === 'head moved'` as that kind. Its headline says the branch moved and nothing failed or was sent back, for example `Ended as the head moved: nothing failed; a new job runs at the new head`. Its reason is the job's `reason`.
- Give `JobView` a `waits` field: while the job runs and `waits_on` is set, one sentence as `JobWait.Describe` in `flai/internal/closeout/closeout.go` words it. Name the kind, the story, the commit (12 characters), the time since, and `held for the upgrade to flai <held>` when `held` is set. It is empty once the job ended and when the record names no wait, as from a flai older than S-0923.
- Tests in `flaiover/src/lib/review.test.ts`:
  - A state job that ended `head moved` gets the new kind and no `failed` in its headline. This test reproduces I-0459.
  - A running job with `waits_on`, with and without `held`, gets its `waits` sentence.
  - A running job without `waits_on`, and an ended one, get none.

It waits for no task: the review page's component reads what this task adds.

## Done when

- `jobView` gives a state job ended as `head moved` its own end kind, and a headline that does not say a step failed.
- `jobView` gives a running job's `waits_on` as one sentence, and nothing when the job names none.
- `flai test` passes on the changed paths.

## Notes
