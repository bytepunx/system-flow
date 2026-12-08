---
id: ADR-0346
title: "A job file that names no flai serve refuses no sync, for the older flai serve that wrote it gives its processes no FLAI_JOB to tell its own sync by"
status: accepted
date: 2026-12-08
supersedes: []
superseded_by: []
refines: [ADR-0344]
---

# ADR-0346 A job file that names no flai serve refuses no sync, for the older flai serve that wrote it gives its processes no FLAI_JOB to tell its own sync by

## Context

[ADR-0344](0344-flai-stream-sync-and-flai-task-done-refuse-while-another-close-out-rebase-and.md) §3 has a job file that names no flai serve (no `serve_pid`) refuse a sync until the next flai serve's sweep ends it. flai serves older than S-0889 write such files. Those serves also set no `FLAI_JOB` in the processes their jobs start, so a sync cannot tell the job's own sync from another's.

S-0889's own close-out showed the cost. Job S-0889-20261208T113036Z, from flai serve 1.115.23, passed every tier. Main then moved, and the close-out script's own `flai stream sync`, built from the story's tree, was refused: the close-out failed after 10m34s. The same refusal hits every story here whose flai is built from a tree holding S-0889 while the host's flai serve predates S-0889's release. In such a story, a close-out whose main moves fails, and so does a rebase and resolve job's rebase.

## Decision

A job file that names no flai serve refuses no sync.

1. `closeout.RunningJob` skips a running job with no `serve_pid`, as it skips one whose flai serve has ended. So `storygit.JobRefusal` refuses only for a job of a flai serve that writes `serve_pid`, which also sets `FLAI_JOB` for the job's processes.
2. The rest of ADR-0344 stands.

## Consequences

- While the host runs a flai serve older than S-0889's release, a sync beside its jobs is not refused. This is how things stood before S-0889 (I-0424). Once the host's flai serve upgrades, every job it starts names it, and the refusal holds.
- A job's own sync is never refused because its flai serve is older than the flai that syncs.

## Alternatives considered

- Keep refusing and treat `FLAI_VERIFY_PROGRESS=1`, which older serves set for close-out and resolve jobs, as a mark of the job's own process. That mark is not set for every job's processes, and it says nothing about which job.
- Keep refusing until the upgrade. Every story whose main moves during its close-out would fail it, and the operator would have to wait for a release to get past it.
