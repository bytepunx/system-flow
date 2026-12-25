---
id: T-4484
type: task
nature: improvement
title: Action constructors for host.process, settings.harness, agent.restart, and agent.stop, checked against the host API
status: done
parent: S-1056
owner: alex
created: 2026-12-23T20:58:55Z
updated: 2026-12-25T07:26:56Z
transitions:
  - to: ready
    at: 2026-12-25T07:04:05Z
    by: agent-S-1056
  - to: in-progress
    at: 2026-12-25T07:04:05Z
    by: agent-S-1056
  - to: done
    at: 2026-12-25T07:26:56Z
    by: agent-S-1056
stream: S-1056
tags: [cli]
touches: [flai/internal/actions/refusal_agent.go, flai/internal/actions/refusal.go, flai/internal/actions/refusal_test.go, flai/internal/hostapi/contract_test.go]
usage:
  source: log
  seconds: 1371
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 336
      output: 11195
      cache_read: 3116695
      cache_write: 110958
      cost: 1.594
  strategic:
    - kind: orchestrator
      seconds: 26
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 8
          output: 60
          cache_read: 269037
          cache_write: 39033
          cost: 0.117
---
# T-4484 Action constructors for host.process, settings.harness, agent.restart, and agent.stop, checked against the host API

## Work

`StartMCP` (`host.process`, `mcp`, `start`), `StartAgent` (`agent.start`), and `TurnOn` (`settings.action`) are on main already. Add the rest in a new file, `flai/internal/actions/refusal_agent.go`, so that the story stays off `action.go` and `action_test.go`, where S-1042 adds to `Examples` (MS-0875):

- `RunUnguarded(harness)`: `settings.harness` with `{name, guard: "none"}`, with a confirm, since the roles then run without flai guard (ADR-0131).
- `DenyProtected(harness)`: `settings.harness` with `{name, deny_protected: true}`, with a confirm.
- `RestartAgent(story)`: `agent.restart` with `{id}`, followed through `agent`.
- `StopAgent(story)`: `agent.stop` with `{id}`, with a confirm, followed through `agent`.
- `RaiseAutoRestarts(n)`: `settings.manifest` setting `agent.auto_restarts` to n, in the params shape `settings.manifest` takes, with a confirm, since it commits the manifest.

Add an `agentRefusalExamples()` to `RefusalExamples` in `refusal.go`, so that `hostapi`'s contract test holds each to the write table.

No constructor sets `key_env` or `spend_key_env`: no button can name the variable (TH-1646).

## Done when

- [ ] Each constructor builds an action whose method and parameters the host API accepts. `refusal_test.go` checks each one, and the contract test in `flai/internal/hostapi` passes.

## Notes

The first layer: the writers in T-4485, T-4486, and the restart-limit task use these constructors.
