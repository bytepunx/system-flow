---
id: T-3792
type: task
nature: remediation
title: "Fix the close-out's integration findings: a sync's own job is named by SyncOptions.Job, and settings.md names FLAI_JOB"
status: done
parent: S-0889
owner: alex
created: 2026-12-08T11:20:53Z
updated: 2026-12-08T11:28:35Z
transitions:
  - to: ready
    at: 2026-12-08T11:20:55Z
    by: agent-S-0889
  - to: in-progress
    at: 2026-12-08T11:20:55Z
    by: agent-S-0889
  - to: done
    at: 2026-12-08T11:28:35Z
    by: agent-S-0889
stream: S-0889
tags: []
touches: [flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, flai/cmd/stream.go, flai/cmd/task_done.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/verifyjob_test.go, docs/operators/settings.md]
usage:
  source: log
  seconds: 460
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 48
      output: 1960
      cache_read: 593620
      cache_write: 15576
      cost: 0.2566
---

# T-3792 Fix the close-out's integration findings: a sync's own job is named by SyncOptions.Job, and settings.md names FLAI_JOB

## Work

## Done when

## Notes
