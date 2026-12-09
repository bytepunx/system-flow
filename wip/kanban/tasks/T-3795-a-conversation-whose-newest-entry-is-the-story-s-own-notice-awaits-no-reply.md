---
id: T-3795
type: task
nature: remediation
title: A conversation whose newest entry is the story's own notice awaits no reply from the other story in AwaitingOther and wait_for_events
status: done
parent: S-0895
owner: alex
created: 2026-12-09T00:10:00Z
updated: 2026-12-09T00:41:08Z
transitions:
  - to: ready
    at: 2026-12-09T00:18:24Z
    by: agent-S-0895
  - to: in-progress
    at: 2026-12-09T00:18:34Z
    by: agent-S-0895
  - to: done
    at: 2026-12-09T00:41:08Z
    by: agent-S-0895
stream: S-0895
tags: [messages, mcp]
touches: [flai/internal/messages/messages.go, flai/internal/messages/messages_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go]
after: [T-3794]
usage:
  source: log
  seconds: 1354
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 50
      output: 271
      cache_read: 1880140
      cache_write: 201266
      cost: 0.8173
---
# T-3795 A conversation whose newest entry is the story's own notice awaits no reply from the other story in AwaitingOther and wait_for_events

## Work

Build the first rule of T-3794's ADR on the sender's side. It waits for T-3794, whose ADR settles the rule this code follows.

- In `flai/internal/messages/messages.go`, add a method that says whether a conversation's newest story entry is a notice written by a given story, and make `AwaitingOtherIn` leave out a conversation whose newest entry is that story's own notice. Leave `Conversation.Awaiting()` as it is, so the recipient's `inbox` still lists the notice as awaiting its reply.
- In `flai/internal/mcpserver/server.go`, make `awaitingReplies` pass over the same conversation, so `wait_for_events` does not answer `end: true` for a notice the story sent.
- Test both in `messages_test.go` and `server_test.go`: a conversation holding only the story's own notice, and one where a plain message follows the notice, which still awaits the other story.

## Done when

- `AwaitingOther` lists no conversation whose newest entry is the story's own notice, and still lists one whose newest entry is a plain message from it.
- `wait_for_events` gives no `end: true` for a story whose only open conversation is its own notice.
- The recipient's `inbox` still shows the notice awaiting its reply.
- `flai test` passes on the changed paths.

## Notes
