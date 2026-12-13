---
id: T-4031
type: task
nature: feature
title: Run one assistant turn per message on its harness and model, resuming the conversation's session, with the operator's permissions
status: done
parent: S-0953
owner: alex
created: 2026-12-11T19:15:52Z
updated: 2026-12-13T00:28:33Z
transitions:
  - to: ready
    at: 2026-12-13T00:09:44Z
    by: agent-S-0953
  - to: in-progress
    at: 2026-12-13T00:09:45Z
    by: agent-S-0953
  - to: done
    at: 2026-12-13T00:28:33Z
    by: agent-S-0953
stream: S-0953
tags: [cli]
touches: [flai/internal/assistant/assistant.go, flai/internal/assistant/assistant_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/agents_state.go, flai/internal/serve/agents_state_test.go, flai/internal/serve/agents.go, flai/internal/serve/role.go, flai/cmd/serve_agent.go, flai/internal/serve/agents_start.go]
after: [T-4060, T-4029]
usage:
  source: log
  seconds: 1128
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 500
      output: 54170
      cache_read: 9613266
      cache_write: 437463
      cost: 5.433
---
# T-4031 Run one assistant turn per message on its harness and model, resuming the conversation's session, with the operator's permissions

## Work

Implement ADR-0373 § 4. Write `flai/internal/assistant/assistant.go`, the turn with no I/O of its own: take a conversation's turn lock, waiting while a turn runs, append the operator's message, start one run through a starter it is given, wait for it, and append the reply, the turn's final text, as the assistant's message, or a `flai` message naming the log when it failed, recording the session the first turn started. Write `flai/internal/serve/assistant.go`, the starter: refuse while the `assistant` host action is off or `assistant.agent` is disabled, saying which; resolve the agent through the launcher as the curator's is; make the run's credential and the HTTP MCP variables (`mcpEnv`) for any harness; start the run with the message, the conversation's session, and its cache; record it in `agents.json` under the project's `assistant` runs by conversation, so that `RunWithCredential` finds it; wait for its process as its parent, and read its final text from its stream-json log. Waits for T-4060, whose harness request it starts, and T-4029, whose store it writes.

## Done when

Tests with a fake starter cover a first turn, a resumed session, a message that waits for a running turn, the reply and a failed turn appended, and the refusals; tests in `serve` cover the run recorded with its credential's hash and found by it, and the reply read from a stream-json log; `flai test` passes on the changed packages.

## Notes
