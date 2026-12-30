---
id: T-4664
type: task
nature: improvement
title: A run's record gives its role and what the operator allowed it for the message, for the MCP server to read
status: done
parent: S-1086
owner: alex
created: 2026-12-30T06:01:07Z
updated: 2026-12-30T06:28:56Z
transitions:
  - to: ready
    at: 2026-12-30T06:16:27Z
    by: system-flow
  - to: in-progress
    at: 2026-12-30T06:16:27Z
    by: system-flow
  - to: done
    at: 2026-12-30T06:28:56Z
    by: agent-S-1086
stream: S-1086
tags: [flai]
touches: [flai/internal/serve/agents.go, flai/internal/serve/agents_state.go, flai/internal/serve/assistant.go, flai/internal/serve/agents_state_test.go, flai/internal/serve/assistant_test.go, flai/internal/serve/agents_test.go]
after: [T-4663]
usage:
  source: log
  seconds: 749
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 132
      output: 4725
      cache_read: 635678
      cache_write: 28162
      cost: 0.4475
---
# T-4664 A run's record gives its role and what the operator allowed it for the message, for the MCP server to read

## Work

Waits for T-4663, which decides what the server reads of a run.

- In `flai/internal/serve`, give the run a credential binds (`AgentState.RunWithCredential`) its role as `flai guard` names it: `plan` for a planner's run, `orchestrate`, `analyze`, `curate`, `assist`, a defined role's own verb, and none for a story's agent. `AgentRun.Role` is empty on the planner's, the orchestrator's, and the analyzer's runs, so read those from where the state keeps the run, or from the run's own `orchestrates`, `analyzes`, and `curates`.
- Record on an assistant's turn what the operator allowed it for the message (`TurnRequest.Allowed`), the names alone, as a field of `AgentRun`. Today only the turn's environment, `FLAI_ALLOW`, and the journal hold them, and the server sees neither.

## Done when

- A test gives each kind of run in one state its role, a story's agent none, and a run started before this change its role too.
- A test shows a turn's record holding what was allowed for its message, and the next turn of the same conversation, allowed nothing, holding none of it.
- `agents.json` written before the field is read as allowing nothing.
- `flai test` passes on the changed paths.

## Notes

`flai/internal/serve/assistant.go` builds the turn's `AgentRun` in `assistantStarter.Run`, where `req.Allowed` is at hand.
