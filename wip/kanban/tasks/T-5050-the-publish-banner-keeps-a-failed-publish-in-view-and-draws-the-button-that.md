---
id: T-5050
type: task
nature: improvement
title: The publish banner keeps a failed publish in view and draws the button that publishes a template its remote lacks
status: backlog
parent: S-1168
owner: alex
created: 2027-01-02T12:04:29Z
updated: 2027-01-02T12:04:29Z
transitions: []
stream: S-1168
tags: [dashboard]
touches: [flaiover/src/lib/publish.ts, flaiover/src/lib/components/PublishBanner.svelte, flaiover/src/lib/components/PublishBanner.svelte.test.ts, flaiover/src/routes/api/publish/+server.ts, flaiover/src/routes/api/publish/publish.test.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, design/components/flaiover/src/lib/components/PublishBanner.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-5048, T-5049]
---
# T-5050 The publish banner keeps a failed publish in view and draws the button that publishes a template its remote lacks

## Work

It waits for T-5048, whose refusal it draws, and T-5049, whose list it reads.

`PublishBanner.svelte` draws a failed publish as plain text inside the block that lists what is ready to publish. When only a template's push failed, the project's release went through, so that block goes at the next read and takes the failure with it.

- **The failure.** Draw it in a place of its own, with `Refusal.svelte`, which draws flai's words and the refusal's buttons. It stays until the next publish, until the operator dismisses it, or until the step it names ends well.
- **A template behind.** `GET /api/publish` passes the preview's list on. The banner names each component, its version, and the remote that lacks it, and draws its action with `Actions.svelte`, which says so while `push` is off and offers its Turn on. The board gives the banner the list and reads it again when the run ends.
- **One step has one button.** When the failure and the list name the same component, draw the button once (`withoutSteps` in `$lib/refusal`).
- A flai older than this sends no list, and the banner then draws what it drew before.

Add a set of props for each new state to the banner's examples. Describe both in `design/system/flaiover-dashboard.md`, in the row of `GET /api/publish` and the item on publishing, and in `docs/users/flaiover.md` under **Publishing**.

## Done when

- [ ] Component tests cover a failure that stays once the plan is empty, its button, and its dismissal; the list with `push` on and off; the same component in both, with one button; and an answer with no list.
- [ ] Component tests cover the button's run: one that ends well, after which the board is asked again, and one that fails, whose words are shown.
- [ ] Route tests cover the list passed on, a refusal's actions passed on, and no flai connected.
- [ ] No text of the banner gives a command to type, and the banner's examples pass `flai check`.
- [ ] The two documents describe it, and `flai test` on the changed paths passes.

## Notes
