---
id: T-3975
type: task
nature: remediation
title: The dashboard design and the flaiover guide say how the review page shows a head-moved job and a job's wait, and I-0459 is closed
status: done
parent: S-0938
owner: alex
created: 2026-12-11T05:19:18Z
updated: 2026-12-11T07:14:13Z
transitions:
  - to: ready
    at: 2026-12-11T07:14:06Z
    by: agent-S-0938
  - to: in-progress
    at: 2026-12-11T07:14:06Z
    by: agent-S-0938
  - to: done
    at: 2026-12-11T07:14:13Z
    by: agent-S-0938
stream: S-0938
tags: [dashboard, docs]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0459-flaiover-s-review-page-headlines-a-state-job-that-ended-as-head-moved-as-a.md, design/issues/summary.md]
after: [T-3972, T-3973, T-3974]
usage:
  source: log
  seconds: 7
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2
      output: 874
      cache_read: 323718
      cache_write: 14227
      cost: 0.1961
---
# T-3975 The dashboard design and the flaiover guide say how the review page shows a head-moved job and a job's wait, and I-0459 is closed

## Work

Describe what T-3972 and T-3974 changed, in the words the page now uses, then close the issue.

- `design/system/flaiover-dashboard.md`, the `/review/:id` row: in the sentences on a state job's end, beside `Not sent back:` and `Interrupted at <step>`, add the head-moved end, its tone, and its reason. In the sentence on what the box shows while a job runs, add the wait line from `waits_on` (ADR-0358 §1) and the upgrade that holds it. Change only those sentences: the row is long and other stories write in it.
- `docs/users/flaiover.md` § Runs on entering a state: add the head-moved end to the ways a job ends, and say that the box names what a running job waits on.
- Close I-0459 with `flai issue close I-0459 --reason` naming T-3972 and T-3974. This writes the issue file and `design/issues/summary.md`.

It waits for T-3972, T-3973, and T-3974: it describes their behaviour and closes the issue once they are done.

## Done when

- `flaiover-dashboard.md` and `docs/users/flaiover.md` describe the head-moved end and the wait line as the page shows them.
- I-0459 is closed with a reason that names the fix.
- `flai test` passes on the changed paths, the markdown lint included.

## Notes
