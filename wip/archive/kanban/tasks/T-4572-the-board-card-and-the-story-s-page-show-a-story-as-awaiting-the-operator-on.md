---
id: T-4572
type: task
nature: remediation
title: The board card and the story's page show a story as awaiting the operator on the thread, linked to it
status: done
parent: S-1067
owner: alex
created: 2026-12-28T20:20:06Z
updated: 2026-12-29T22:20:49Z
transitions:
  - to: ready
    at: 2026-12-29T21:41:21Z
    by: agent-S-1067
  - to: in-progress
    at: 2026-12-29T21:41:21Z
    by: agent-S-1067
  - to: done
    at: 2026-12-29T22:20:48Z
    by: agent-S-1067
stream: S-1067
tags: [dashboard]
touches: [flaiover/src/lib/server/board.ts, flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, design/components/flaiover/src/lib/components/BoardCard.examples.json, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts"]
after: [T-4571]
usage:
  source: log
  seconds: 2367
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 68
      output: 10027
      cache_read: 2115289
      cache_write: 88318
      cost: 1.0939
---
# T-4572 The board card and the story's page show a story as awaiting the operator on the thread, linked to it

## Work

Criterion 2, what the dashboard shows. It waits for T-4571, whose card fields it reads. Today the card and the page's status line say only `BLOCKED`, and the reason stands in the page's History section alone.

- `flaiover/src/lib/server/board.ts` passes the card's block reason and thread on.
- `BoardCard.svelte` says `Awaiting you on TH-nnnn` in place of `BLOCKED` when the card names a thread, and links the thread as the inbox does. With another reason it keeps `BLOCKED`, with the reason as its title. Add an example of each to the component's examples file.
- The item page's status line says the same, from the open interval's reason.
- Take the colours and the words from the design system's guidance.

## Done when

- Component tests cover the success path: a card and a page of a story awaiting the operator name the thread and link it. They also cover the failure paths:
  - a card from an older flai, with `blocked` alone, still shows `BLOCKED`
  - a block with another reason shows no thread
  - a closed block shows nothing
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1067.
