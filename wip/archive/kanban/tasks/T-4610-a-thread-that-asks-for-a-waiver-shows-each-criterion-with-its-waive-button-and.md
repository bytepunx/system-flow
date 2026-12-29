---
id: T-4610
type: task
nature: improvement
title: A thread that asks for a waiver shows each criterion with its Waive button, and its resolve takes a reason when one is left unsettled
status: done
parent: S-1075
owner: alex
created: 2026-12-28T23:58:24Z
updated: 2026-12-29T13:29:30Z
transitions:
  - to: ready
    at: 2026-12-29T13:29:29Z
    by: agent-S-1075
  - to: in-progress
    at: 2026-12-29T13:29:29Z
    by: agent-S-1075
  - to: done
    at: 2026-12-29T13:29:30Z
    by: agent-S-1075
stream: S-1075
tags: [dashboard]
touches: [flaiover/src/lib/components/WaiverAsk.svelte, flaiover/src/lib/components/WaiverAsk.svelte.test.ts, design/components/flaiover/src/lib/components/WaiverAsk.examples.json, flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, flaiover/src/lib/server/repo.ts]
after: [T-4608]
usage:
  source: log
  seconds: 1
  estimated: true
  priced_by: harness
  models: []
---
# T-4610 A thread that asks for a waiver shows each criterion with its Waive button, and its resolve takes a reason when one is left unsettled

## Work

- **What it shows.** A new `WaiverAsk.svelte`, drawn by `Threads.svelte` above the reply box of a thread that asks a waiver: each criterion's number and words, and whether it is ticked, waived by whom and why, or neither.
- **Waive.** While one is unsettled it draws the served action with `Actions.svelte`: **Waive criteria 2, 3**, which asks first. A waiver of the operator's own words is still given on the story's page, which the box links.
- **Resolve.** The thread's **resolve** posts no reason today. While a named criterion is unsettled and nobody has answered, it opens a field for a reason beside **Resolve without waiving**, and says that the story stays held until the criterion is ticked or waived. The route already takes `reason`.
- **A refusal.** `post` in `Threads.svelte` keeps only a refusal's words. Keep its actions too, so that a page that was out of date shows the reason with the Waive button.
- `Thread` in `flaiover/src/lib/server/repo.ts` gains the field. A flai that serves none, being older, gives the thread as today.

The page follows `thread` and `item` changes already, so the box shows a waiver given elsewhere with no reload.

S-1066 puts Reply and Resolve on the review page too. If it has landed, give its Resolve the same field and set this task's touches.

Write `WaiverAsk.examples.json` for the new component. `Threads.examples.json` needs a change only if a prop of `Threads.svelte` changes.

It waits for T-4608, which serves the state, the action, and the refusal.

## Done when

- `Threads.svelte.test.ts` covers the thread before any waiver, after one, and after both, and a resolve that then posts at once.
- Tests cover a resolve with a reason, one with an empty reason that posts nothing, a refused resolve that shows its button, a waive refused as a conflict, and a page that cannot write, which draws no button.
- A thread that asks no waiver renders and resolves as before.
- `flai test` passes on the changed paths, and `flai check --strict` finds no `components.examples`.

## Notes

Drafted by planner-S-1075.
