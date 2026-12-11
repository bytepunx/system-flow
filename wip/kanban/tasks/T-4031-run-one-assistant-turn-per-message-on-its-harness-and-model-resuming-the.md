---
id: T-4031
type: task
nature: feature
title: Run one assistant turn per message on its harness and model, resuming the conversation's session, with the operator's permissions
status: backlog
parent: S-0953
owner: alex
created: 2026-12-11T19:15:52Z
updated: 2026-12-11T19:15:52Z
transitions: []
stream: S-0953
tags: [cli]
touches: [flai/internal/assistant/assistant.go, flai/internal/assistant/assistant_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go]
after: [T-4028, T-4029]
---
# T-4031 Run one assistant turn per message on its harness and model, resuming the conversation's session, with the operator's permissions

## Work

Write `flai/internal/assistant/assistant.go` and `flai/internal/serve/assistant.go`: on a message, append it to the conversation, start one turn on the assistant agent's harness and model with its definition and the project's prompt, resuming the conversation's harness session, under a per-run MCP credential acting with the operator's permissions; append the reply as it is written and record the session; run one turn per conversation at a time, queueing a message sent while one runs; refuse while the assistant is disabled or its host action is off. Hold the run in `flai/internal/guard/roles.go` to what the ADR allows. Waits for T-4028 and T-4029, whose role and store it uses.

## Done when

Tests with a fake harness cover a turn, a resumed session, a queued message, the reply appended, the refusals, and the guard's rules, and `flai test` passes on the changed packages.

## Notes
