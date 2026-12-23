---
id: S-1001
type: story
nature: feature
title: The explorer and the verifier are role files whose definitions flai generates, and the story role names the sub-agents it may hand work to
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:08:57Z
updated: 2026-12-23T00:39:57Z
transitions: []
tags: [cli, template, conventions]
topics: [cli, template, conventions, go]
touches: [flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/roles/definition.go, flai/internal/roles/definition_test.go, flai/internal/roles/baseline.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/explore.md, flai/internal/roles/baseline/verify.md, flai/internal/roles/baseline/story.md, template/root/design/workflows/roles/explore.md, template/root/design/workflows/roles/verify.md, template/root/design/workflows/roles/story.md, design/workflows/roles/explore.md, design/workflows/roles/verify.md, design/workflows/roles/story.md, flai/internal/harness/adapters.go, flai/internal/harness/harness_test.go, flai/internal/guard/writes.go, flai/internal/guard/writes_test.go, flai/cmd/guard.go, flai/cmd/role.go, flai/cmd/role_test.go, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go, docs/users/flai-reference.md, template/root/.claude/agents/explorer.md, template/root/.claude/agents/verifier.md, ".claude/agents/explorer.md", ".claude/agents/verifier.md", design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/workflow-agents.md, docs/users/flai.md, design/system/flai-cli.md, template/CHANGELOG.md, design/system/agent-context.md, design/system/agent-adapters.md, docs/operators/index.md]
after: [S-0998]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 306
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 84
          output: 21700
          cache_read: 4004310
          cache_write: 108406
          cost: 2.1024
    - kind: orchestrator
      seconds: 88
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 48
          output: 304
          cache_read: 1657014
          cache_write: 300538
          cost: 0.7124
        - model: claude-sonnet-5-5
          input: 1
          output: 4
          cache_read: 4272
          cache_write: 3453
          cost: 0.0065
forecast:
  duration: 1h34m
  delivery: 2026-12-23T03:46:00Z
  basis: "Its own forecast of 1h34m; 6th in the pull order with an in-progress limit of 2, behind S-1014, S-0241, S-0997, S-0998, S-0999 and S-1000."
  by: flai
  at: 2026-12-22T17:47:07Z
finalized:
  by: alex
  at: 2026-12-23T00:39:57Z
---
# S-1001 The explorer and the verifier are role files whose definitions flai generates, and the story role names the sub-agents it may hand work to

## Goal

The explorer and the verifier are defined as the strategic roles are: role files, `explore.md` and `verify.md`, from which flai generates their harness definitions into `.flai-cache/agents/` (ADR-0236), for each harness flai drives that has sub-agents. The template ships no static `.claude/agents` copy; this repository's become links. The story role names the sub-agents it may hand work to, and a project may define more.

## Acceptance criteria

- [ ] `flai/internal/roles` parses a sub-agent role file in the ADR's format, and `flai check` reports `roles.file` and `roles.definition` for one that breaks it
- [ ] flai embeds `explore.md` and `verify.md`, whose bodies, tools, and models are today's `.claude/agents/explorer.md` and `verifier.md`; the template ships them, this repository carries them, and the baseline test holds them equal
- [ ] The story role names the sub-agents it may hand work to, and the baseline names the explorer and the verifier
- [ ] For `claude-code`, `subAgents` builds the `--agents` JSON from the generated definitions, with the role's model from `agent.roles` over the file's, and refuses the Agent tool a sub-agent the story role does not name; a test shows the definitions equal today's
- [ ] `flai role definition --write` writes `explorer.md` and `verifier.md` to `.flai-cache/agents/` and prints the link command for each `.claude/agents` file that is not the link; `flai check` reports `roles.definition` for a copy that differs, as for the strategic roles
- [ ] `flai guard` judges a sub-agent read-only from its generated definition, as ADR-0236 has it for a strategic role
- [ ] The template ships no `.claude/agents/explorer.md` or `verifier.md`, and this repository's are links the operator makes
- [ ] `design/workflows/roles/README.md` has a section `## Sub-agent roles`, `design/system/workflow-agents.md` § Today › The explorer and the verifier names the role files, and `docs/users/flai.md` § Sub-agents says how to change one

## Tasks
- T-4241 The roles package parses sub-agent role files and the story role's list of sub-agents, and checks them
- T-4242 The baseline explore.md and verify.md hold today's explorer and verifier, and the baseline story.md names them
- T-4243 The claude-code adapter and the guard take the sub-agents' definitions generated from their role files
- T-4244 flai role definition --write writes the sub-agents' definitions, the template drops its static copies, and this repository's become links
- T-4245 The roles README, workflow-agents.md, and the user guide describe the sub-agent role files
- T-4268 agent-context.md, agent-adapters.md, and the operator guide name the sub-agent role files in place of the static copies

## Notes

- Today `subAgents` in `flai/internal/harness/adapters.go` reads `.claude/agents/<def>.md` through `readDefinition`, maps `explore` to `explorer` and `verify` to `verifier` in `claudeCodeRoles`, and applies a role's model; `roles.Generate` in `flai/internal/roles/definition.go` generates the strategic roles' definitions. `ReadOnlyAgents` in `flai/internal/guard/writes.go` reads the `tools` line of `.claude/agents/<type>.md`.
- `.claude/` is a path Claude Code protects: the story's agent writes there only through the permission prompt, and the story is accepted by the operator alone (ADR-0106). The operator makes this repository's two links, as for the strategic roles (ADR-0236).
- OpenCode has no sub-agents in flai today (`flai/internal/harness/opencode.go`), so only `claude-code` takes the definitions.

### Planning

- Touches, all files (re-planned by planner-S-1001):
  - `flai/internal/roles/roles.go`, `roles_test.go`, `story.go`, `story_test.go`, `definition.go`, `definition_test.go`, `baseline.go`, `baseline_test.go`, `baseline/explore.md`, `baseline/verify.md`, `baseline/story.md`: layout. Parsing, generation, and the embedded baselines; the story role's sub-agent list. `story.go`, `story_test.go`, and `baseline/story.md` do not exist yet: S-0998 writes them.
  - The template's and this repository's `design/workflows/roles/explore.md`, `verify.md`, and `story.md`: design (criteria 2 and 3).
  - `flai/internal/harness/adapters.go`, `harness_test.go`: layout. `subAgents`, `claudeCodeRoles`, and `readDefinition`.
  - `flai/internal/guard/writes.go`, `writes_test.go`: layout. `ReadOnlyAgents` and `builtinRoleTools`.
  - `flai/cmd/guard.go`: layout. Its help says a sub-agent is read-only by its `.claude/agents/<agent_type>.md`, which criterion 6 changes.
  - `flai/cmd/role.go`, `role_test.go`, `flai/internal/check/check_roles.go`, `flai/internal/check/roles_test.go`: layout. `flai role definition --write`, `agentCopies`, and their tests.
  - `docs/users/flai-reference.md`: layout. It is generated from the commands' help, and `reference_test.go` fails while it is stale; the help of `flai guard` and of `flai role definition` both change.
  - `template/root/.claude/agents/explorer.md`, `verifier.md`, `.claude/agents/explorer.md`, `verifier.md`: declared by the epic; removed from the template, made links here.
  - `design/workflows/roles/README.md` and its template copy, `design/system/workflow-agents.md`, `docs/users/flai.md`: design and docs (criterion 8). Its own README section.
  - `design/system/flai-cli.md`: co-change (60%). § Commands says what `flai role definition --write` writes.
  - `template/CHANGELOG.md`: co-change (18%). The template gains two role files and drops two definitions.
  - `design/system/agent-context.md`, `design/system/agent-adapters.md`, `docs/operators/index.md`: layout, found by the static files' names. Each says the explorer and the verifier are static `.claude/agents` files, or that the operator links only the four strategic roles.
  - Left out from `flai touches suggest`: `settings.md` (15%), since no setting is added; `harness.go` (10%), which the prompt's sub-agent text in S-0998's baseline covers; `design/system/strategic-agents.md` (11%), which describes the strategic roles' links only.
  - Left out on purpose: `flai/internal/hostapi/hostapi.go` `ProjectRoles`, which lists `roles.Baseline` on the dashboard. The sub-agent roles are assumed kept apart from the strategic baseline list, as S-0998 keeps the story role, so the dashboard's list and `roles.reserved` need no change. `flai/cmd/guard_test.go` and `flai/internal/guard/guard_test.go` write their own read-only `verifier.md`; the generated one is read-only too, so they still pass.
- `after`: S-0998. This story reads the story role file, `baseline/story.md`, and its parser, `flai/internal/roles/story.go`, which S-0998 writes, and adds the sub-agent list to both.
- Tasks: T-4241 (the parser), then T-4242 (the baseline files it parses), then T-4243 (generation, the adapter, and the guard read them), then T-4244 (the command, the check, and the template's copies), then T-4245 and T-4268 together (the documents, no path in common).
- Forecast 1h34m, as `flai forecast` gives it for size 48 (117 s per unit over 184 done feature stories in the large band). Kept: the seven touches added since the epic's plan, a help paragraph, a regenerated reference, two test files, and three document lines, are counted in the size and are no harder than it says.
- Cost of delay: no value yet. `flai cod S-1001` finds no inputs on the story or on E-0040. TH-1527 asks the operator for them on the epic; the plan's thread on this story asks again. Once they are set, this story's value is its share of E-0040's by forecast.
