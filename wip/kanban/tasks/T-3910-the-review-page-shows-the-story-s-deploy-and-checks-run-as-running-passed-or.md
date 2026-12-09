---
id: T-3910
type: task
nature: feature
title: The review page shows the story's deploy and checks run as running, passed, or failed, with a collapsible live output pane, with tests
status: backlog
parent: S-0921
owner: alex
created: 2026-12-09T17:22:22Z
updated: 2026-12-09T17:22:22Z
transitions: []
stream: S-0921
tags: [flaiover, dashboard, kluster]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, design/system/flaiover-dashboard.md, design/system/kluster.md]
after: [T-3907, T-3908, T-3909]
---
# T-3910 The review page shows the story's deploy and checks run as running, passed, or failed, with a collapsible live output pane, with tests

## Work

Show what T-3905's ADR names on the review page. It waits for T-3907, whose notification makes the page read again; for T-3908, which writes another section of `design/system/flaiover-dashboard.md`; and for T-3909, which writes another section of `design/system/kluster.md`, so that no two tasks of one layer change one file.

- In `flaiover/src/lib/components/Review.svelte`, on T-3907's notification for the page's story, read the checks status and the kluster part again, so a deploy or checks run that starts while the page is open shows without a reload. Today `watchChecks` follows a run only when it ran at load or started from the page.
- In the Checks section, `#review-checks`, show the run as `running`, `passed`, or `failed`, in words and colour, with the blue pulsing `checking` dot while it runs, and put its output in a `LogFeed`, open while it runs and folded once it ended, in place of the plain `<pre>`.
- In the Criteria section's kluster part (`klusterView` in `flaiover/src/lib/review.ts`), give the deploy row and the checks row the same three states, with the `deploying` or `checking` dot while each runs.
- Test in `Review.svelte.test.ts` a checks run that starts after load and shows on the notification, the three states, and the pane folding at the end; and the view's states in `review.test.ts`.
- Write the new behaviour in `design/system/flaiover-dashboard.md`'s `/review/:id` row, in the sentences on the Checks section and the kluster namespace, and in `design/system/kluster.md` § What item_get, the review page, and the pack name (S-0662).

## Done when

- The review page shows the story's deploy and checks run as running, passed, or failed as they change, without a reload, and the checks output follows live in a pane that folds; the vitest tests show it.

## Notes

S-0910 changes `Review.svelte` and its test to re-read a state's runs job on the `resolve` notification; sync first and follow its pattern.
