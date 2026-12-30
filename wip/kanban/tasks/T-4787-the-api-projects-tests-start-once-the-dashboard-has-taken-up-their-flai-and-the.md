---
id: T-4787
type: task
nature: remediation
title: The /api/projects tests start once the dashboard has taken up their flai, and the side-by-side test measures no time
status: done
parent: S-1112
owner: alex
created: 2026-12-30T15:43:27Z
updated: 2026-12-30T16:43:53Z
transitions:
  - to: ready
    at: 2026-12-30T16:39:47Z
    by: agent-S-1112
  - to: in-progress
    at: 2026-12-30T16:39:47Z
    by: agent-S-1112
  - to: done
    at: 2026-12-30T16:43:53Z
    by: system-flow
stream: S-1112
tags: [dashboard, tests]
touches: [flaiover/src/routes/api/projects/projects.test.ts]
usage:
  source: log
  seconds: 246
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 8
      output: 3155
      cache_read: 946274
      cache_write: 49975
      cost: 0.6522
    - model: claude-sonnet-5-6
      input: 20
      output: 8657
      cache_read: 338236
      cache_write: 100556
      cost: 0.3718
---
# T-4787 The /api/projects tests start once the dashboard has taken up their flai, and the side-by-side test measures no time

## Work

`connect` in `projects.test.ts` resolves 30 ms after it sends its proof, whether or not the registry has taken the connection up. On a loaded host it resolves first, so `GET` finds no connected project and asks nothing: `mostAtOnce` stays 0.

- Make `connect` resolve only once the project's hub says it is connected, for instance with `connectedWithin(registry().hub(project.key), <ms>)` from `$lib/server/agent`. When that time passes first, reject with an error naming the project. Keep the time below vitest's 5 s limit, so that the error is what the run reports.
- Rewrite "serves calls made at once side by side, not one after another (S-0186)" to hold every answer until nine glance asks are in, in place of a 300 ms answer. Drop its check that the calls end within 900 ms, which a loaded host can fail too. Keep its check that at least nine asks are held at once.
- Count only the three glance methods, since each call also asks `settings.get`.
- Add a test that reproduces I-0600: delay `AgentHub.prototype.adopt` well past 30 ms, connect, and check that the project is connected when `connect` resolves. See it fail with the 30 ms wait before you fix it, and write that in the narrative.

It waits for no task.

## Done when

- No test in the file goes on after a fixed delay that stands for the connection being taken up.
- The reproducing test failed before the fix and passes after it.
- A flai the registry never takes up makes `connect` reject, naming the project, and a test covers it.
- The side-by-side test fails when the route's calls are made one after another, checked by hand by awaiting each `GET` in turn, and has no wall-clock check.
- `flai test` passes on the file.

## Notes
