---
id: T-3793
type: task
nature: remediation
title: A job file that names no flai serve refuses no sync, since the older flai serve that wrote it gives its processes no FLAI_JOB
status: done
parent: S-0889
owner: alex
created: 2026-12-08T11:41:57Z
updated: 2026-12-08T11:50:11Z
transitions:
  - to: ready
    at: 2026-12-08T11:41:59Z
    by: agent-S-0889
  - to: in-progress
    at: 2026-12-08T11:42:00Z
    by: agent-S-0889
  - to: done
    at: 2026-12-08T11:50:11Z
    by: agent-S-0889
stream: S-0889
tags: []
touches: [flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/storygit/sync_test.go, flai/cmd/stream.go, design/adrs, design/system/workflow.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md]
usage:
  source: log
  seconds: 491
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 55
      output: 2256
      cache_read: 683446
      cache_write: 17933
      cost: 0.2955
---
# T-3793 A job file that names no flai serve refuses no sync, since the older flai serve that wrote it gives its processes no FLAI_JOB

## Work

S-0889's second close-out (job S-0889-20261208T113036Z) passed every tier. Then main moved, and the close-out script's own `flai stream sync` was refused. The job came from flai serve 1.115.23, which predates S-0889. That serve writes no `serve_pid` and passes no `FLAI_JOB`, and ADR-0344 §3 had a job file that names no flai serve refuse. So a job of such a serve refuses its own syncs: the close-out script's round after main moves, and the resolve and state jobs' rebase. Record in a new ADR, refining ADR-0344 §3, that such a job refuses nothing. Make `closeout.RunningJob` skip it, and say so in the design and the docs.

## Done when

- `closeout.RunningJob` answers no running job for a job file without `serve_pid`, and its test says so.
- An ADR refining ADR-0344 §3 records why.
- workflow.md, flai-cli.md, and docs/users/flai.md say a job of a flai serve older than S-0889 refuses no sync.

## Notes
