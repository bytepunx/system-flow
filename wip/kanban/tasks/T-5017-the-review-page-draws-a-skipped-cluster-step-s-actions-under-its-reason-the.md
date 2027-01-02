---
id: T-5017
type: task
nature: remediation
title: The review page draws a skipped cluster step's actions under its reason, the guides say so, and I-0531 is closed
status: backlog
parent: S-1158
owner: alex
created: 2027-01-02T11:19:50Z
updated: 2027-01-02T11:19:50Z
transitions: []
stream: S-1158
tags: [flaiover, docs, tests]
touches: [flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/components/LogFeed.svelte, flaiover/src/lib/components/LogFeed.svelte.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, design/components/flaiover/src/lib/components/LogFeed.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0531-the-kluster-request-answers-and-the-kluster-skip-carry-their-actions-but-the.md, design/issues/summary.md]
after: [T-5015, T-5016]
---
# T-5017 The review page draws a skipped cluster step's actions under its reason, the guides say so, and I-0531 is closed

## Work

It waits for T-5015, whose `actions` on each of `resolve.status`'s `state_steps` it reads, and for T-5016, since it closes the issue both fix.

The review page lists a state job's steps, each with its reason, through `stateStepRow` in `$lib/review.ts` and the `steps` of `LogFeed.svelte`. The reason of a skipped cluster step names **Turn on kluster** or **Turn on checks**, but the page draws no such button.

- Add `actions` to `StateJobStep`, untrusted, and to `JobStepRow`, read with `actionsOf`.
- Add `actions` to `FeedStep` in `LogFeed.svelte`, and draw them with `Actions.svelte` under the step's reason. A feed of other steps, as on the Deployments page, gives none and looks as it does now.
- Draw them only while the dashboard can write, as the page does its other buttons.
- The page reads a running job again every few seconds. A button's outcome must stay through those reads, and go when another job takes the job's place.
- Add an example of a step skipped with its button to `LogFeed.examples.json`.

In `design/system/flaiover-dashboard.md`, say it in a list item of its own under "Where the buttons show", and add `actions` to the row of `GET /api/items/:id/resolve`. In `docs/users/flaiover.md`, say under **Runs on entering a state** that a step skipped for a host action that is off has its **Turn on** button, and that turning it on does not run the skipped step: the next job that reaches the step does.

Close I-0531 with `flai issue close I-0531 --reason`, naming S-1035 for the refusal `flai serve` answers, and this story for the rest.

## Done when

- A component test shows **Turn on kluster** as a button under the reason of a skipped deploy step, in the validating lane's job on the review page. It fails on the code before the change.
- Tests cover the other cases: **Turn on checks** on a skipped checks step, a job from an older flai whose steps have no `actions`, `actions` that is not a list, and a step that failed or passed. Each of the last three draws no button and changes nothing else.
- Tests show the action while the `settings` host action is off, drawn as `Actions.svelte` draws it, and no button while the dashboard cannot write.
- A test shows a button's outcome kept when the same job is read again, and gone when a later job takes its place.
- No page shows a command to type but the one that turns `settings` on, which `no-host-commands.test.ts` holds.
- I-0531 is closed with a reason that says what fixed each half, and `design/issues/summary.md` is in step.
- `flai test` passes on the changed paths, and `flai check --strict` is clean.

## Notes
