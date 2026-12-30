---
id: T-4642
type: task
nature: improvement
title: The assistant's chat and page link the IDs in a title, the operator's messages, and an error
status: done
parent: S-1083
owner: agent
created: 2026-12-29T22:00:15Z
updated: 2026-12-30T11:16:26Z
transitions:
  - to: ready
    at: 2026-12-30T11:13:49Z
    by: agent-S-1083
  - to: in-progress
    at: 2026-12-30T11:13:49Z
    by: agent-S-1083
  - to: done
    at: 2026-12-30T11:16:26Z
    by: agent-S-1083
stream: S-1083
tags: [dashboard]
touches: [flaiover/src/lib/components/AssistantChat.svelte, flaiover/src/lib/components/AssistantChat.svelte.test.ts, flaiover/src/routes/assistant/+page.svelte, flaiover/src/routes/assistant/page.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4641]
usage:
  source: log
  seconds: 157
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 215
      output: 3291
      cache_read: 530419
      cache_write: 35940
      cost: 0.4603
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
