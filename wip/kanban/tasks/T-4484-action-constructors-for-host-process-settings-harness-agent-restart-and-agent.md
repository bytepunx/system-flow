---
id: T-4484
type: task
nature: improvement
title: Action constructors for host.process, settings.harness, agent.restart, and agent.stop, checked against the host API
status: backlog
parent: S-1056
owner: alex
created: 2026-12-23T20:58:55Z
updated: 2026-12-24T16:32:39Z
transitions: []
stream: S-1056
tags: [cli]
touches: [flai/internal/actions/action.go, flai/internal/actions/action_test.go]
usage:
  source: sum
  seconds: 0
  models: []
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

Add to `flai/internal/actions/action.go` the constructors this story's refusals need and the other stories' constructor tasks do not write: `host.process` (process and action), `settings.harness` (the harness and the one field to set: `key_env`, `guard`, `deny_protected`, or `spend_key_env`), `agent.restart`, and `agent.stop`, each with its label and the host action its method needs. Reuse `settings.action` and `agent.start` where S-1031, S-1033, or S-1034 has landed them. S-1033's `TurnOn` already builds `settings.action`. If no `agent.start` constructor is on main when the story starts, write it here too, since B41 carries it after `host.process` (TH-1625).

## Done when

- [ ] Each constructor builds an action whose method and parameters the host API accepts, and `action_test.go` checks it against the host API's method list.

## Notes

The first layer: the writers in T-4485 and T-4486 use these constructors.
