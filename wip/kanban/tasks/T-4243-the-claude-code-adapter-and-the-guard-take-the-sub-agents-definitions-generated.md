---
id: T-4243
type: task
nature: feature
title: The claude-code adapter and the guard take the sub-agents' definitions generated from their role files
status: backlog
parent: S-1001
owner: alex
created: 2026-12-17T21:12:44Z
updated: 2026-12-17T22:50:37Z
transitions: []
stream: S-1001
tags: [cli]
touches: [flai/internal/roles/definition.go, flai/internal/roles/definition_test.go, flai/internal/harness/adapters.go, flai/internal/harness/harness_test.go, flai/internal/guard/writes.go, flai/internal/guard/writes_test.go, flai/cmd/guard.go, docs/users/flai-reference.md]
after: [T-4242]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 2
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 13
          cache_read: 62782
          cache_write: 17925
          cost: 0.0294
---
# T-4243 The claude-code adapter and the guard take the sub-agents' definitions generated from their role files

## Work

Generate a sub-agent's definition with `roles.Generate` in `definition.go`. Make `subAgents` in `flai/internal/harness/adapters.go` build the `--agents` JSON from the generated definitions of the sub-agents the story role names, in place of `readDefinition` on `.claude/agents`, with the role's model from `agent.roles` over the file's, and deny the Agent tool any other. Make `ReadOnlyAgents` in `flai/internal/guard/writes.go` read a sub-agent's tools from its generated definition. Test that the baseline gives today's JSON, and that `TestClaudeCodeRunsEachRolesModel` still passes. Waits for T-4242, whose baseline files it generates from.

## Done when

- The tests pass, and nothing in `adapters.go` or `writes.go` reads `.claude/agents/explorer.md` or `verifier.md`.

## Notes
