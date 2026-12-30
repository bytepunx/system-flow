---
id: T-4463
type: task
nature: improvement
title: flai's text in the orchestrator panel, search hits, the inbox, the acceptance dialog, and item History is drawn through LogText
status: done
parent: S-1050
owner: alex
created: 2026-12-23T05:55:29Z
updated: 2026-12-30T09:22:00Z
transitions:
  - to: ready
    at: 2026-12-30T09:14:54Z
    by: agent-S-1050
  - to: in-progress
    at: 2026-12-30T09:14:59Z
    by: agent-S-1050
  - to: done
    at: 2026-12-30T09:22:00Z
    by: agent-S-1050
stream: S-1050
tags: [dashboard]
touches: [flaiover/src/lib/components/OrchestratorPanel.svelte, flaiover/src/lib/components/OrchestratorPanel.svelte.test.ts, flaiover/src/routes/search/+page.svelte, flaiover/src/routes/search/search.svelte.test.ts, flaiover/src/lib/components/InboxView.svelte, flaiover/src/lib/components/Inbox.svelte.test.ts, flaiover/src/lib/components/AcceptConfirm.svelte, flaiover/src/lib/components/AcceptConfirm.svelte.test.ts, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts"]
usage:
  source: log
  seconds: 421
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 40
      output: 7991
      cache_read: 3192809
      cache_write: 69396
      cost: 1.2801
    - model: claude-sonnet-5-6
      input: 28
      output: 14172
      cache_read: 696436
      cache_write: 183041
      cost: 0.669
---
# T-4463 flai's text in the orchestrator panel, search hits, the inbox, the acceptance dialog, and item History is drawn through LogText

## Work

Criteria 1, 3, and 4 for these places. It waits for nothing in this story; the story waits for S-1049's `LogText`, which links IDs.

- `OrchestratorPanel.svelte`'s last decisions, `InboxView.svelte`'s notes, `AcceptConfirm.svelte`'s blockers, and, on the item page, the block reason in History and each unticked criterion's words draw their text with `LogText`.
- In `AcceptConfirm.svelte`, the error that stops the preview, and the reason no release is cut (`preview.plan.skipped`), go through `LogText` too.
- A search hit's snippet is drawn with `LogText`. flai sends it as plain text with no highlight, and it sits beside the hit's title link, not inside it, so no link sits inside another. The title link stays as it is. Settled on TH-1597.
- flai cuts a snippet at a fixed width, so an ID that touches the snippet's leading or trailing `…` may be cut. Draw the word at such an edge as plain text, and the rest with `LogText`.

## Done when

- Each component's test finds a link for an ID in its text, and the search test still finds the hit's title link to its result.
- Tests also find that an ID cut at either end of a snippet is not a link, that the acceptance dialog's error links the ID it names, and that a text with no ID is drawn as it is.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.

Changed by planner-S-1050 on 2026-12-29, as approved on TH-1732: the two `AcceptConfirm.svelte` texts, the cut IDs of a snippet, and the second item of Done when. The cut is `Snippet`'s in `flai/internal/search/search.go`: `S-1050` can end as `S-105…`, and `MS-0123` can start as `…S-0123`.
