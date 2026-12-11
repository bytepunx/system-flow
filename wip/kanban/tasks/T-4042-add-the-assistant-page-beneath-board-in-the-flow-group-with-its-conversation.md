---
id: T-4042
type: task
nature: feature
title: Add the Assistant page beneath Board in the Flow group, with its conversation rail, chat, new conversation, and delete
status: backlog
parent: S-0955
owner: alex
created: 2026-12-11T19:16:48Z
updated: 2026-12-11T19:16:48Z
transitions: []
stream: S-0955
tags: [dashboard]
touches: [flaiover/src/routes/assistant/+page.svelte, flaiover/src/routes/assistant/+page.ts, flaiover/src/routes/assistant/page.svelte.test.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts]
after: [T-4040, T-4041]
---
# T-4042 Add the Assistant page beneath Board in the Flow group, with its conversation rail, chat, new conversation, and delete

## Work

Add `/assistant`: `PageSidebar` with a `ConversationTile` per conversation from T-4040's model and New conversation at its top, the selected conversation in `AssistantChat`, opening it marking it read; a tile's `Menu` by right-click or long-press to delete after asking, refused with its reason while its turn runs; and a notice naming the host action or the disabled assistant, with how to turn it on, while sending is not allowed. Add Assistant beneath Board in the Flow group of `sitemenu.ts`. Waits for T-4040 and T-4041, whose model and components it puts together.

## Done when

The page test covers the order, opening, sending, deleting, and the disabled notice, `sitemenu.test.ts` covers the entry's place, and the flaiover tiers pass under `flai test` on the files.

## Notes
