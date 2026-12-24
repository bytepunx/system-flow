---
id: T-4463
type: task
nature: improvement
title: flai's text in the orchestrator panel, search hits, the inbox, the acceptance dialog, and item History is drawn through LogText
status: backlog
parent: S-1050
owner: alex
created: 2026-12-23T05:55:29Z
updated: 2026-12-23T05:55:29Z
transitions: []
stream: S-1050
tags: [dashboard]
touches: [flaiover/src/lib/components/OrchestratorPanel.svelte, flaiover/src/lib/components/OrchestratorPanel.svelte.test.ts, flaiover/src/routes/search/+page.svelte, flaiover/src/routes/search/search.svelte.test.ts, flaiover/src/lib/components/InboxView.svelte, flaiover/src/lib/components/Inbox.svelte.test.ts, flaiover/src/lib/components/AcceptConfirm.svelte, flaiover/src/lib/components/AcceptConfirm.svelte.test.ts, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts"]
---
# T-4463 flai's text in the orchestrator panel, search hits, the inbox, the acceptance dialog, and item History is drawn through LogText

## Work

Criteria 1, 3, and 4 for these places. It waits for nothing in this story; the story waits for S-1049's `LogText`, which links IDs.

- `OrchestratorPanel.svelte`'s last decisions, `InboxView.svelte`'s notes, `AcceptConfirm.svelte`'s blockers, and the block reason in the item page's History draw their text with `LogText`.
- A search snippet keeps its highlight: split the snippet's highlighted and plain runs first, and link the IDs inside each run, so a link never crosses a highlight. The hit's own link to its result stays as it is.

## Done when

- Each component's test finds a link for an ID in its text, and the search test still finds the highlight.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.
