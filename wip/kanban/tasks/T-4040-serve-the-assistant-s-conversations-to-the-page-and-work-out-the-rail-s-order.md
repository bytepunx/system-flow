---
id: T-4040
type: task
nature: feature
title: Serve the assistant's conversations to the page and work out the rail's order, unread marks, and running state from the notices
status: backlog
parent: S-0955
owner: alex
created: 2026-12-11T19:16:35Z
updated: 2026-12-11T19:16:35Z
transitions: []
stream: S-0955
tags: [dashboard]
touches: [flaiover/src/routes/api/assistant/+server.ts, "flaiover/src/routes/api/assistant/[id]/+server.ts", flaiover/src/lib/assistant.ts, flaiover/src/lib/assistant.test.ts]
---
# T-4040 Serve the assistant's conversations to the page and work out the rail's order, unread marks, and running state from the notices

## Work

Add the API routes `/api/assistant` (list, send a new conversation) and `/api/assistant/[id]` (get, send, read, delete) over S-0954's host methods, and write `flaiover/src/lib/assistant.ts`: the rail's tiles ordered by the last message's time, newest first, each with its unread and running state, kept current from the turn notices on the events socket with no timer, and the selected conversation's messages with the reply growing as notices arrive. First layer: the page builds on it.

## Done when

`assistant.test.ts` covers the order, the unread mark set and cleared, the running state from start to end, and a growing reply, and the flaiover tiers pass under `flai test` on the files.

## Notes
