---
id: T-3899
type: task
nature: improvement
title: The review page re-reads resolve.status on a resolve notification for its story while it follows no job, with a test
status: done
parent: S-0910
owner: alex
created: 2026-12-09T05:09:03Z
updated: 2026-12-09T17:16:00Z
transitions:
  - to: ready
    at: 2026-12-09T17:04:14Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T17:05:41Z
    by: system-flow
  - to: done
    at: 2026-12-09T17:16:00Z
    by: agent-S-0910
stream: S-0910
tags: [flaiover, dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flaiover/src/lib/events.ts, flaiover/src/lib/server/agent.ts]
after: [T-3897]
usage:
  source: log
  seconds: 619
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 53
      output: 335
      cache_read: 2597826
      cache_write: 100701
      cost: 1.0627
---
# T-3899 The review page re-reads resolve.status on a resolve notification for its story while it follows no job, with a test

## Work

Build the page side of the decision T-3897 records; it waits for T-3897 because it builds what that ADR decides. It shares no path with T-3898, so the two run together.

- In `flaiover/src/lib/components/Review.svelte`, subscribe with `listen` from `$lib/events` (as `flaiover/src/lib/components/PlanAction.svelte` and `flaiover/src/routes/board/+page.svelte` do) to `resolve` notifications. On one naming the page's story, while the page follows no running job, re-read `resolve.status` with `loadResolve` and follow the job it finds as `followResolve` does for one found on load. Unsubscribe when the page leaves or the story changes, and keep the `resolveToken` guard so a late answer for another story is dropped. Re-read on the socket's reconnect too (`askAgain`).
- In `flaiover/src/lib/components/Review.svelte.test.ts`, under `describe('a job a state's runs started (S-0814)')`, mock `$lib/events` as `flaiover/src/routes/items/[id]/item.svelte.test.ts` does, and add a test that reproduces I-0421: the page loads with no job, a `resolve` notification for the story arrives, and the page shows the running state job without a reload. Add one that a notification for another story reads nothing, and keep the test that an ended job on load reads `resolve.status` once.
- In `design/system/flaiover-dashboard.md`, rewrite the `/review/:id` row's sentence "The page does not poll for a job otherwise: one that starts while the page is open, with no press, shows after a reload ([I-0421])" to say the page re-reads on the notification, with the ADR's link.
- In `docs/users/flaiover.md`, under **Runs on entering a state.**, replace "Otherwise, reload the page to see a job that started while it was open." with what the page now does.

## Done when

- The new test fails without the change and passes with it, and the existing review page tests pass.
- `flai test` on the changed paths passes.
- The design row and the user guide say the page shows a state job that starts while it is open.

## Notes
