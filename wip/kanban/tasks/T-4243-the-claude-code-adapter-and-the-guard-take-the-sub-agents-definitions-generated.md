---
id: T-4243
type: task
nature: feature
title: The claude-code adapter and the guard take the sub-agents' definitions generated from their role files
status: backlog
parent: S-1001
owner: alex
created: 2026-12-17T21:12:44Z
updated: 2026-12-29T21:27:06Z
transitions: []
stream: S-1001
tags: [cli]
touches: [flai/internal/roles/definition.go, flai/internal/roles/definition_test.go, flai/internal/harness/adapters.go, flai/internal/harness/harness_test.go, flai/internal/guard/writes.go, flai/internal/guard/writes_test.go, flai/cmd/guard.go, docs/users/flai-reference.md, flai/internal/harness/harness.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/agents_test.go]
after: [T-4242]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 5
          output: 33
          cache_read: 163557
          cache_write: 35369
          cost: 0.0735
---
# T-4243 The claude-code adapter and the guard take the sub-agents' definitions generated from their role files

## Work

Generate a sub-agent's definition with `roles.Generate` in `definition.go`. Make `subAgents` in `flai/internal/harness/adapters.go` build the `--agents` JSON from the generated definitions of the sub-agents the story role names, in place of `readDefinition` on `.claude/agents`, with the role's model from `agent.roles` over the file's, and deny the Agent tool any other. Make `ReadOnlyAgents` in `flai/internal/guard/writes.go` read a sub-agent's tools from its generated definition, and change the help of `flai guard` in `flai/cmd/guard.go`, which says a sub-agent is read-only by its `.claude/agents/<agent_type>.md`. Run `make flai-reference` to regenerate `docs/users/flai-reference.md`, since `reference_test.go` fails while it is stale. Make `verifierOff` in `flai/internal/harness/harness.go` hold too when the story role does not name the verifier, so that its agent is told to review the diff itself (ADR-0405 §7), and keep what `DisabledRoles` denies today (ADR-0372 §4). Test that the baseline gives today's JSON, and that `TestClaudeCodeRunsEachRolesModel` still passes. Waits for T-4242, whose baseline files it generates from.

## Done when

- Tests cover a sub-agent role file that does not parse, which refuses the start with the file named; a sub-agent the project turned off; and a story role that names no verifier, whose prompt tells its agent to review the diff itself.
- The tests pass, and nothing in `adapters.go` or `writes.go` reads `.claude/agents/explorer.md` or `verifier.md`.
- `docs/users/flai-reference.md` matches the help of `flai guard`.

## Notes

- Planner (planner-E-0040, 2026-12-29): `subAgents` passes a sub-agent's definition only when `agent.roles` gives it a model; otherwise Claude Code reads `.claude/agents/` itself. With generated definitions it passes every sub-agent the story role names, since the links dangle in a worktree until `flai role definition --write` runs there (D-0474).
- Planner (planner-S-1001, 2026-12-29), three points the code raises, proposed for `## Work` on TH-1533:
  - A strategic run has no story role, yet the planner, the orchestrator, the analyzer, and the curator hand search to the explorer, and the orchestrator hands a story in review to the verifier. `subAgents` serves those runs too. Once the template ships no copy, Claude Code finds neither there, so pass both generated definitions to a strategic run, a defined role's included, and test it. The tests in `harness_test.go` that expect one definition in a strategic run's `--agents` change with it.
  - "Any other" is a sub-agent that has a role file and that the story role leaves out. Deny each by name, `Agent(<name>)`, as `disallowedRoles` does. The task sub-agents, `general-purpose` and the fork, have no role file and stay allowed.
  - Tests that hold today's reading of `.claude/agents` and change here: `TestTheOrchestratorIsRefusedOnce` in `flai/internal/serve/orchestrate_test.go`, which expects a refusal without `verifier.md`; `TestAStorysRolesResolveAndADisabledRoleIsDenied` in `flai/internal/serve/agents_test.go`, which expects no `--agents`; and, in `harness_test.go`, `TestClaudeCodeRunsEachRolesModel`, which expects no `--agents` with no roles and a refusal without `explorer.md`, and `TestTheTemplatesDefinitionsRead`, which reads the template's two files T-4244 removes.
