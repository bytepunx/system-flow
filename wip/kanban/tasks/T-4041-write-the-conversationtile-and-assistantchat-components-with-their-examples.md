---
id: T-4041
type: task
nature: feature
title: Write the ConversationTile and AssistantChat components with their examples
status: backlog
parent: S-0955
owner: alex
created: 2026-12-11T19:16:42Z
updated: 2026-12-11T19:16:42Z
transitions: []
stream: S-0955
tags: [dashboard]
touches: [flaiover/src/lib/components/ConversationTile.svelte, flaiover/src/lib/components/ConversationTile.svelte.test.ts, flaiover/src/lib/components/AssistantChat.svelte, flaiover/src/lib/components/AssistantChat.svelte.test.ts, design/components/flaiover/src/lib/components/ConversationTile.examples.json, design/components/flaiover/src/lib/components/AssistantChat.examples.json]
---
# T-4041 Write the ConversationTile and AssistantChat components with their examples

## Work

Write `ConversationTile.svelte`: the conversation's title, the date and time of its last message in the upper right corner in the operator's time zone, a clear unread mark, and a pulsing indicator while its turn runs, honouring reduced motion. Write `AssistantChat.svelte`: the messages in order with author and time, the assistant's replies rendered as markdown the way the dashboard renders documents, a reply growing as it is written, and a box to send that waits while a turn runs. Both take props only, with examples for each state. First layer, beside T-4040, with no file in common.

## Done when

Tests cover each state of the tile and the chat's sending, waiting, and rendering, the examples check passes, and the flaiover tiers pass under `flai test` on the files.

## Notes
