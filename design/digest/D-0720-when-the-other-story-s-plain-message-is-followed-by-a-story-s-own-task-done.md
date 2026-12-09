---
id: D-0720
title: "When the other story's plain message is followed by a story's own task-done notice, Conversation.Awaiting() names the other story, so wait_for_events does not hold the story's agent for the reply it owes; S-0895 left this as it was"
kind: decision
sources: [S-0895, I-0452]
topics: [agents, messages, flai, go, code]
paths: [flai/internal/messages/messages.go, flai/internal/mcpserver/server.go, flai/internal/serve/agents_activity.go, design/adrs/0347-a-story-s-own-task-done-notice-makes-its-conversation-await-no-reply-on-that.md]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0720 When the other story's plain message is followed by a story's own task-done notice, Conversation.Awaiting() names the other story, so wait_for_events does not hold the story's agent for the reply it owes; S-0895 left this as it was

S-0895 fixed I-0452 under [ADR-0347](../adrs/0347-a-story-s-own-task-done-notice-makes-its-conversation-await-no-reply-on-that.md): a story's own task-done notice makes its conversation await no reply on that story's side. ADR-0347 left `Conversation.Awaiting()` unchanged, since the recipient's inbox, `flai message`, and the dashboard read it.

That leaves one case outside I-0452, which S-0895's narrative records under Decisions:

```text
Left as it was, outside I-0452: when the other story's plain message is followed by the story's own notice, Awaiting() names the other story, so wait_for_events does not hold the story's agent for the reply it owes. answeredFrom now counts such a conversation answered, so a run asked on it starts again and its inbox shows the message.
```

So a story that owes the other story a reply, and then sends a task-done notice before replying, is no longer told by `Awaiting()` that the reply is its own. Its agent finds the message in its inbox when it starts again, but `wait_for_events` does not keep it working for that reply. No issue records the gap. A story that changes how `Awaiting()` or `awaitingReplies` reads notices should settle it.

ADR-0347 §1 also skips the story's own notices rather than keying on the newest entry alone, so an unanswered plain message of the story's own behind a notice still awaits the other story.

Sources: S-0895 (`wip/archive/agents/S-0895.md` § Decisions), I-0452.
