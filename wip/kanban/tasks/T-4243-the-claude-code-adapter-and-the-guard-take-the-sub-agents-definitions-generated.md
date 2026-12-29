---
id: T-4243
type: task
nature: feature
title: The claude-code adapter and the guard take the sub-agents' definitions generated from their role files
status: backlog
parent: S-1001
owner: alex
created: 2026-12-17T21:12:44Z
updated: 2026-12-29T21:45:07Z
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
      seconds: 34
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 5
          output: 33
          cache_read: 163557
          cache_write: 35369
          cost: 0.0735
        - model: claude-opus-5-6
          input: 5
          output: 42
          cache_read: 180784
          cache_write: 51885
          cost: 0.2868
---
# T-4243 The claude-code adapter and the guard take the sub-agents' definitions generated from their role files

## Work

Generate a sub-agent's definition with `roles.Generate` in `definition.go`. Make `subAgents` in `flai/internal/harness/adapters.go` build the `--agents` JSON from generated definitions, in place of `readDefinition` on `.claude/agents`, with the role's model from `agent.roles` over the file's:

- For a story's agent, pass the sub-agents its story role names. Deny it each other sub-agent that has a role file by name, `Agent(<name>)`, as `disallowedRoles` does. The task sub-agents, `general-purpose` and the fork, have no role file and stay allowed.
- For a strategic run, which has no story role, pass the explorer and the verifier beside the role's own definition when the role's `definition.tools` holds `Agent`, a defined role's included. The assistant's and the merger's leave it out, so their `--agents` stays as it is.
- For a story's agent, leave out a sub-agent the project turned off, and keep what `DisabledRoles` denies today (ADR-0372 §4). A strategic run gets both, turned off or not.

Make `ReadOnlyAgents` in `flai/internal/guard/writes.go` read a sub-agent's tools from its generated definition, and change the help of `flai guard` in `flai/cmd/guard.go`, which says a sub-agent is read-only by its `.claude/agents/<agent_type>.md`. Run `make flai-reference` to regenerate `docs/users/flai-reference.md`, since `reference_test.go` fails while it is stale. Make `verifierOff` in `flai/internal/harness/harness.go` hold too when the story role does not name the verifier, so that its agent is told to review the diff itself (ADR-0405 §7).

Test that the baseline gives today's definitions. Change the tests that hold today's reading of `.claude/agents`: `TestTheOrchestratorIsRefusedOnce` in `flai/internal/serve/orchestrate_test.go`, which expects a refusal without `verifier.md`; `TestAStorysRolesResolveAndADisabledRoleIsDenied` in `flai/internal/serve/agents_test.go`, which expects no `--agents`; and, in `harness_test.go`, `TestClaudeCodeRunsEachRolesModel`, which expects no `--agents` with no roles and a refusal without `explorer.md`, `TestTheTemplatesDefinitionsRead`, which reads the template's two files T-4244 removes, and those that expect one definition in a strategic run's `--agents`. Waits for T-4242, whose baseline files it generates from.

## Done when

- Tests cover a sub-agent role file that does not parse, which refuses the start with the file named; a sub-agent the project turned off, which a story's agent is denied and a strategic run still gets; and a story role that names no verifier, whose prompt tells its agent to review the diff itself.
- Tests cover a strategic run whose role has the Agent tool, which gets both definitions with no file under `.claude/agents`; one whose role has not, which gets its own alone; and a story's agent, which is denied by name a sub-agent its story role leaves out and no task sub-agent.
- The tests pass, and nothing in `adapters.go` or `writes.go` reads `.claude/agents/explorer.md` or `verifier.md`.
- `docs/users/flai-reference.md` matches the help of `flai guard`.

## Notes

- Planner (planner-E-0040, 2026-12-29): `subAgents` passes a sub-agent's definition only when `agent.roles` gives it a model; otherwise Claude Code reads `.claude/agents/` itself. With generated definitions it passes every sub-agent the story role names, since the links dangle in a worktree until `flai role definition --write` runs there (D-0474).
- Planner (planner-S-1001, 2026-12-29): the Work for strategic runs, and for what is denied, was agreed on TH-1533.
- Planner (planner-S-1001, 2026-12-29), two points checked in the code:
  - `flai serve` fills `DisabledRoles` for a story's agent alone, since ADR-0372 §4 turns a role off "in each story's session". So leaving out a sub-agent the project turned off changes nothing in a strategic run: it gets both definitions, as it finds both today. Agreed on TH-1533.
  - The role files are under the project's design folder, which `Request` does not name. Read them in `flai/internal/harness` from `Request.Root` and its manifest's `layout.design`, with the reader T-4230 of S-0998 needs for `story.md`. A root with no manifest, as many harness tests have, takes the baseline. Then `builtinFile` in `flai/internal/serve/agents_start.go` and `builtin` in `flai/internal/pilot/run.go` need no change, and a container's inner run reads the checkout it mounts.
