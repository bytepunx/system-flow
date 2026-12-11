---
id: T-3974
type: task
nature: remediation
title: The review page's job box shows a head-moved end in warn and a running job's wait, with tests
status: done
parent: S-0938
owner: alex
created: 2026-12-11T05:19:10Z
updated: 2026-12-11T07:14:01Z
transitions:
  - to: ready
    at: 2026-12-11T07:03:26Z
    by: agent-S-0938
  - to: in-progress
    at: 2026-12-11T07:03:26Z
    by: agent-S-0938
  - to: done
    at: 2026-12-11T07:14:01Z
    by: agent-S-0938
stream: S-0938
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts]
after: [T-3972]
usage:
  source: log
  seconds: 635
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2
      output: 559
      cache_read: 207188
      cache_write: 9106
      cost: 0.1255
---
# T-3974 The review page's job box shows a head-moved end in warn and a running job's wait, with tests

## Work

Draw what T-3972 adds to `jobView` in the job box (`jobBox`, `resolve-job`) of `flaiover/src/lib/components/Review.svelte`.

- Give the new end kind a tone in `END_TONE`: `warn` or `muted`, not `danger`, since nothing failed. The `resolve-end` region already shows the headline and the reason.
- While the job runs and its view's `waits` is set, show it under where the job is, as `Waits on <waits>.`, with a test id such as `resolve-waits`.
- Tests in `flaiover/src/lib/components/Review.svelte.test.ts`, beside the state job tests (`Runs on entering`):
  - A page loaded on a state job ended `head moved` shows `data-end` set to the new kind, no `failed`, and the reason. This test reproduces I-0459.
  - A page following a running state job whose `waits_on` names a held kluster deploy shows the wait line with the release.
  - The line is gone once the job ends.

It waits for T-3972, whose `jobView` fields it draws.

## Done when

- The review page shows a state job ended as `head moved` without `failed` and in no `danger` tone, with its reason.
- The review page shows a running job's `waits_on` in the job box, and nothing when there is none.
- `flai test` passes on the changed paths, svelte-check included.

## Notes
