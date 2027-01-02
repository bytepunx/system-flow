---
id: T-5013
type: task
nature: improvement
title: The review page says why a close-out, a job, or a check could not run, and draws the steps that clear it as buttons
status: backlog
parent: S-1157
owner: alex
created: 2027-01-02T11:16:00Z
updated: 2027-01-02T11:16:00Z
transitions: []
stream: S-1157
tags: [flaiover, tests]
touches: [flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-5010, T-5011]
---
# T-5013 The review page says why a close-out, a job, or a check could not run, and draws the steps that clear it as buttons

## Work

It waits for T-5010 and T-5011, whose `error` and `actions` on `resolve.status`'s job and on `checks.status`'s run it reads. It can run beside the task on the other agents' runs, since they share no file.

- Add `error` and `actions` to `ResolveJob` and `ChecksStatus` in `$lib/review.ts`, `actions` untrusted and read with `actionsOf`.
- `loadResolve` in `Review.svelte` passes over a close-out that ended. Show one that is the story's last job and has an `error`: its headline says that the close-out could not run, and its reason is the error. Show it on its own where the Acceptance section is left out, as a state job's box is, since the story is still in progress. A close-out that ran, and passed or failed, still shows nothing here.
- Under the reason of any ended job that has `actions`, draw them with `Actions.svelte`. Leave out a **Rebase and resolve** that the page offers already.
- In the Checks section, show the run's `error` under its steps, and its `actions` under that. While a run is under way neither shows.
- A button's outcome stays with the job or the run it was drawn for, so that a job asked for again drops it.

In `design/system/flaiover-dashboard.md`, say it in a paragraph of its own under **Actions a message carries**, and bring the rows of `GET /api/items/:id/checks` and `GET /api/items/:id/resolve` in line. In `docs/users/flaiover.md`, add a sentence to **Checks** and a paragraph on a close-out that could not run under "Reviewing a story".

## Done when

- Component tests show **Make the image** as a button, with flai's words above it, for a close-out that could not run on a story in progress, for a rebase and resolve and a state job that ended so, and for a checks run whose check did not start. They fail on the code before the change.
- Tests cover the other cases: a job or a run from an older flai without the fields, `actions` that is not a list, a close-out that ran and failed, and one that is running each draw no button and change nothing else.
- A test shows the action with its host action off drawn as **Turn on agent**, as `Actions.svelte` does.
- A test shows that a run or job started after the button was clicked drops the old button and its outcome.
- No page shows a command to type, which `no-host-commands.test.ts` holds.
- `flai test` passes on the changed paths.

## Notes
