---
id: T-4638
type: task
nature: improvement
title: A criterion, its evidence and waiver, and a thread under a blocker link the IDs they name
status: done
parent: S-1082
owner: agent
created: 2026-12-29T22:00:06Z
updated: 2026-12-30T10:43:01Z
transitions:
  - to: ready
    at: 2026-12-30T10:38:15Z
    by: system-flow
  - to: in-progress
    at: 2026-12-30T10:38:15Z
    by: system-flow
  - to: done
    at: 2026-12-30T10:43:01Z
    by: agent-S-1082
stream: S-1082
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/CriterionWaiver.svelte, flaiover/src/lib/components/CriterionWaiver.svelte.test.ts]
after: [T-4637]
usage:
  source: log
  seconds: 286
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 509
      output: 4498
      cache_read: 708205
      cache_write: 53769
      cost: 0.6638
---
# T-4638 A criterion, its evidence and waiver, and a thread under a blocker link the IDs they name

## Work

Criteria 3, 4, and 7. It waits for the lane and blocker task, which changes the same page.

- A criterion's words and its evidence's test line go through `LogText`; the evidence's task is an `IdLink` in its code style.
- `CriterionWaiver.svelte` draws a waiver's reason and flai's refusal with `LogText`.
- A thread under a blocker: its title and last entry through `LogText`, and `on S-nnnn` or `on T-nnnn` through `IdLink`. Its own link, built by hand, becomes an `IdLink` that leads where it did.
- The error of a refused reply or resolve on that thread goes through `LogText`.

## Done when

- The tests find a link for an ID in a criterion, in an evidence line, in a waiver's reason, in a refused waiver, in a thread's title, in its last entry, and in a refused reply, and the evidence task's and the thread's item links.
- A thread on the story itself shows no item, and a thread with no entry shows no last line.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. planner-S-1082 changed Work and Done when on 2026-12-30, as approved on TH-1739: the page lists only threads on the story and its tasks, so none is on a path.
