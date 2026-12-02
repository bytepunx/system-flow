---
id: T-3694
type: task
nature: remediation
title: The review page offers Rebase and resolve only for what a rebase clears, shows the entry job running in its place, and says what a story waiting on kluster waits for
status: done
parent: S-0866
owner: alex
created: 2026-12-02T19:32:17Z
updated: 2026-12-02T20:02:54Z
transitions:
  - to: ready
    at: 2026-12-02T19:51:21Z
    by: agent-S-0866
  - to: in-progress
    at: 2026-12-02T19:51:21Z
    by: agent-S-0866
  - to: done
    at: 2026-12-02T20:02:54Z
    by: agent-S-0866
stream: S-0866
tags: [flaiover, review]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts]
after: [T-3692, T-3693]
usage:
  source: log
  seconds: 693
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 85
      output: 21734
      cache_read: 6885834
      cache_write: 141689
      cost: 2.6683
---
# T-3694 The review page offers Rebase and resolve only for what a rebase clears, shows the entry job running in its place, and says what a story waiting on kluster waits for

## Work

I-0438: `resolveAt` in `flaiover/src/lib/components/Review.svelte` offers Rebase and resolve whenever `blockers.length` is non-zero, so the page offered it for S-0065 and S-0066, whose blockers no rebase clears. The page follows the job for a story's entry into review only when it loads. A press while that job runs is refused with 422, and the page shows the refusal in place of the job.

- Offer Rebase and resolve under the blockers only when the preview's field from T-3692 says a rebase and resolve can clear them, and name the blocker it clears. Keep the `failure` and `queue` offers as they are.
- While a state job for the story's entry into review runs, show it with its step, as the page shows a resolve job, in place of the button. When a resolve is refused because that job runs, follow the job with `loadResolve()` rather than only showing the refusal.
- When the only blocker is `kluster`, deploy or checks not ended or not passed at the head, say the story waits for its namespace's deploy and checks at that commit, so it does not read as stuck.
- Test it in `flaiover/src/lib/components/Review.svelte.test.ts`, and in `flaiover/src/lib/review.test.ts` for any helper you add:
  - S-0065's blockers, an undone path and an unticked criterion, offer no Rebase and resolve.
  - S-0066's blocker, kluster checks not ended, offers none and shows the waiting line.
  - `verify_behind_main` offers it.
  - A refusal while the entry job runs shows the job and its step.

Waits for T-3692, whose preview field it reads. Waits for T-3693, which changes the same `Review.svelte` and its tests.

## Done when

- Rebase and resolve appears under the blockers only when the preview says a rebase and resolve clears them.
- A running entry job shows in its place.
- A kluster-only hold names what it waits for.
- The tests above pass with `flai test` on the changed paths, svelte-check included.

## Notes
