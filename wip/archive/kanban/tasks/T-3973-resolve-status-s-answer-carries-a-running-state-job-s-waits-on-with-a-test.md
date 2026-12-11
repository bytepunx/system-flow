---
id: T-3973
type: task
nature: remediation
title: resolve.status's answer carries a running state job's waits_on, with a test
status: done
parent: S-0938
owner: alex
created: 2026-12-11T05:19:03Z
updated: 2026-12-11T07:13:55Z
transitions:
  - to: ready
    at: 2026-12-11T07:00:11Z
    by: agent-S-0938
  - to: in-progress
    at: 2026-12-11T07:00:12Z
    by: agent-S-0938
  - to: done
    at: 2026-12-11T07:13:55Z
    by: agent-S-0938
stream: S-0938
tags: [dashboard]
touches: [flai/internal/hostapi/resolve_status_test.go]
usage:
  source: log
  seconds: 823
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
# T-3973 resolve.status's answer carries a running state job's waits_on, with a test

## Work

The review page reads a story's job through the host method `resolve.status` (`flai/internal/hostapi/resolve_status.go`). Its answer embeds `closeout.JobStatus`, and so `closeout.Job`, whose `WaitsOn` field S-0923 added as `waits_on`. The answer should already carry it, but no test says so. Without that field the page cannot show what a job waits on.

- Add a case to `flai/internal/hostapi/resolve_status_test.go`, beside `TestResolveStatusAnswersAStatesRunsJob`. Write a running state job whose record has `WaitsOn` (a kluster deploy, a story, a commit, `Since`, and `Held`). Assert that the JSON answer carries `waits_on` with each field.
- When the answer drops it, for example because `resolveStateStepOn` rebuilds the job, fix `resolve_status.go` so that it carries it, and add that file to this task's touches.

It waits for no task. It shares no path with T-3972 (review.ts), so the two can run together.

## Done when

- A test asserts that `resolve.status` answers a running state job's `waits_on` with its kind, story, commit, since, and held.
- `flai test` passes on the changed paths.

## Notes
