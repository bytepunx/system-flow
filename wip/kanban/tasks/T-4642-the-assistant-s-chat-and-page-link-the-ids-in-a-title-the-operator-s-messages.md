---
id: T-4642
type: task
nature: improvement
title: The assistant's chat and page link the IDs in a title, the operator's messages, and an error
status: backlog
parent: S-1083
owner: agent
created: 2026-12-29T22:00:15Z
updated: 2026-12-30T00:26:50Z
transitions: []
stream: S-1083
tags: [dashboard]
touches: [flaiover/src/lib/components/AssistantChat.svelte, flaiover/src/lib/components/AssistantChat.svelte.test.ts, flaiover/src/routes/assistant/+page.svelte, flaiover/src/routes/assistant/page.svelte.test.ts]
after: [T-4641]
---
# T-4642 The assistant's chat and page link the IDs in a title, the operator's messages, and an error

## Work

Criteria 4 and 5. It waits for the stream task, since both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732), and it uses what that task did for white space and for an ID that flai cut.

- `AssistantChat.svelte`: the chat's title, each message of the operator's, and the reason that nothing can be sent, through `LogText`.
- `routes/assistant/+page.svelte`: the line that says why the assistant is off, the errors of the list and of a conversation that could not be read, which one snippet draws, and the refused deletion's error in the dialog. The tile, the menu's label, and the delete dialog's title stay text.

## Done when

- The tests find a link for an ID in the title, in an operator's message whose line breaks stay, and in a conversation that could not be read. A chat with no title still says so.
- Tests also cover a list that could not be read, a refused deletion, the assistant off, and a title cut inside an ID, which stays text.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. Changed by planner-S-1083 on 2026-12-30, as approved on TH-1741.
