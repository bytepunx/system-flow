---
id: T-4061
type: task
nature: feature
title: Run the dashboard's assistant sends in flai serve and answer once the message is in the conversation
status: done
parent: S-0954
owner: alex
created: 2026-12-13T01:20:45Z
updated: 2026-12-13T02:18:44Z
transitions:
  - to: ready
    at: 2026-12-13T01:20:54Z
    by: agent-S-0954
  - to: in-progress
    at: 2026-12-13T02:04:28Z
    by: agent-S-0954
  - to: done
    at: 2026-12-13T02:18:44Z
    by: agent-S-0954
stream: S-0954
tags: [cli]
touches: [flai/internal/serve/assistanthost.go, flai/internal/serve/assistanthost_test.go, flai/internal/serve/serve.go, flai/internal/assistant/assistant.go, flai/internal/assistant/assistant_test.go]
after: [T-4036, T-4037]
usage:
  source: log
  seconds: 856
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1422
      output: 22363
      cache_read: 3322679
      cache_write: 229459
      cost: 2.4398
---
# T-4061 Run the dashboard's assistant sends in flai serve and answer once the message is in the conversation

## Work

Implement in `flai/internal/serve/assistanthost.go` the `Host` interface T-4037 declares in hostapi for the assistant, and set it in `serve.go` where the other `Host` fields are set (`o.Host.Images`). Its on-check is `CheckAssistant`; its delete is `DeleteConversation`; its send runs `Assist` in a goroutine under the project's own context, not the request's, and answers the conversation's id once the operator's message is in it, before the turn ends (ADR-0374 §2). It refuses, with nothing written, what `Assist` refuses and a send to a conversation whose turn runs. `assistant.Send` gives no word when the message is appended, so give it one in `flai/internal/assistant/assistant.go`, such as a callback called with the conversation once the message is in it, keeping `flai assistant send` as it is. Waits for T-4037, whose interface it implements, and T-4036, which also changes `serve.go`.

## Done when

Tests cover a send that answers before its turn ends, a refused send with nothing written, and a delete while a turn runs, with a fake starter, and `flai test` passes on `flai/internal/serve` and `flai/internal/assistant`.

## Notes
