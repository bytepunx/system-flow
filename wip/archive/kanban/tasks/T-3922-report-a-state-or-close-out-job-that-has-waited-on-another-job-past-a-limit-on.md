---
id: T-3922
type: task
nature: remediation
title: Report a state or close-out job that has waited on another job past a limit, on its story's thread and to the operator
status: done
parent: S-0923
owner: alex
created: 2026-12-09T18:11:15Z
updated: 2026-12-09T19:38:35Z
transitions:
  - to: ready
    at: 2026-12-09T19:09:10Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T19:09:10Z
    by: system-flow
  - to: done
    at: 2026-12-09T19:38:35Z
    by: agent-S-0923
stream: S-0923
tags: [serve, close-out, flai]
touches: [flai/internal/serve/jobwait.go, flai/internal/serve/jobwait_test.go, flai/internal/serve/verifyjob.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go]
after: [T-3918]
usage:
  source: log
  seconds: 1765
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 947
      output: 39404
      cache_read: 6550445
      cache_write: 375178
      cost: 4.2432
---
# T-3922 Report a state or close-out job that has waited on another job past a limit, on its story's thread and to the operator

## Work

Criterion 3. Write a watch in a new file, `flai/internal/serve/jobwait.go`. The verify pass's look in `flai/internal/serve/verifyjob.go` runs it once a minute. It reads the waits-on field T-3918 writes on each running close-out and state job's record. When a job has waited past a limit, it opens one thread on the job's story to the operator, as `flai serve`. The thread names the job, what it waits on (kind, story, commit), since when, and why that has not ended when the record says, such as held for the upgrade to a version.

Write one thread per job and wait. Resolve it once the wait ends or the job ends. Reuse the thread helpers in `flai/internal/sendback/sendback.go` (`Thread`, and a title beside `StateJobTitle`). Mark the thread for the operator alone (ADR-0345): only the operator can unstick a held job.

Take the limit as a constant of 15 minutes. That is long past a deploy's usual minute and well within the drain's 45. Write no new setting. If the story's agent finds a setting needed, it adds the setting to `docs/operators/settings.md` and says why in the narrative.

Waits for T-3918, whose waits-on field this task reads.

## Done when

- `jobwait_test.go` covers a state job whose wait passes the limit: one thread opens on its story, naming what it waits on. A second look opens none. The thread is resolved once the wait ends.
- A wait shorter than the limit opens no thread.
- `sendback_test.go` covers the new title.
- `flai test` passes on the changed paths.

## Notes

Layer 2, beside T-3919 and T-3920, with no path in common.
