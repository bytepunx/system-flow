---
id: S-1001
type: story
nature: feature
title: The explorer and the verifier are role files whose definitions flai generates, and the story role names the sub-agents it may hand work to
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:08:57Z
updated: 2027-01-02T12:28:32Z
transitions: []
tags: [cli, template, conventions]
topics: [cli, template, conventions, go]
touches: [flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/roles/definition.go, flai/internal/roles/definition_test.go, flai/internal/roles/baseline.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/explore.md, flai/internal/roles/baseline/verify.md, flai/internal/roles/baseline/story.md, template/root/design/workflows/roles/explore.md, template/root/design/workflows/roles/verify.md, template/root/design/workflows/roles/story.md, design/workflows/roles/explore.md, design/workflows/roles/verify.md, design/workflows/roles/story.md, flai/internal/harness/adapters.go, flai/internal/harness/harness_test.go, flai/internal/guard/writes.go, flai/internal/guard/writes_test.go, flai/cmd/guard.go, flai/cmd/role.go, flai/cmd/role_test.go, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go, docs/users/flai-reference.md, template/root/.claude/agents/explorer.md, template/root/.claude/agents/verifier.md, ".claude/agents/explorer.md", ".claude/agents/verifier.md", design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/workflow-agents.md, docs/users/flai.md, design/system/flai-cli.md, template/CHANGELOG.md, design/system/agent-context.md, design/system/agent-adapters.md, docs/operators/index.md, flai/internal/harness/harness.go, design/conventions/delegation.md, flai/internal/serve/orchestrate_test.go, flai/internal/serve/agents_test.go, docs/operators/settings.md, flai/internal/workitem/front-matter-fields.txt]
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
      seconds: 1430
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 130
          output: 37243
          cache_read: 5795774
          cache_write: 189363
          cost: 3.4194
        - model: claude-opus-5-6
          input: 98
          output: 50533
          cache_read: 8036572
          cache_write: 427069
          cost: 6.0349
    - kind: orchestrator
      seconds: 279
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 72
          output: 458
          cache_read: 2388916
          cache_write: 421232
          cost: 1.0304
        - model: claude-opus-5-6
          input: 34
          output: 295
          cache_read: 1202397
          cache_write: 279491
          cost: 1.8262
        - model: claude-sonnet-5-5
          input: 1
          output: 4
          cache_read: 4272
          cache_write: 3453
          cost: 0.0065
cost_of_delay:
  value: 157.35
  by: planner-E-0040
  at: 2027-01-02T09:12:21Z
forecast:
  duration: 1h47m
  delivery: 2027-01-02T23:32:00Z
  basis: "Its own forecast of 1h47m; 14th in the pull order with an in-progress limit of 2, behind S-1148, S-1167, S-1159, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999 and S-1000."
  by: flai
  at: 2027-01-02T12:28:32Z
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

- Revisited on 2027-01-02 by planner-E-0040, against main at `f26ff7b8f`, once the epic had its cost of delay input (TH-1527). The value is new, and one touch is added: `flai/internal/workitem/front-matter-fields.txt`, from design (ADR-0427), for the fields T-4241 adds (TH-1536). The six tasks, their layers, and the `after` stand.
  - S-1115 plans a third static sub-agent, the cold reader. T-4242 says what to do if it lands first. It is no `after`: neither story reads the output of the other.
  - The two links under `.claude/` are protected paths. The delegate may now agree to such a story (ADR-0433 §7), but this one also changes `story.md`, which S-1000 holds for the operator alone once it lands.
- Revisited on 2026-12-29 by planner-S-1001, after planner-E-0040 the same day, against main at `5345d3590`. The six tasks, their layers, and `after` stand. Three touches were added, found by searching the code for what the story removes (`readDefinition`, `claudeCodeRoles`, `explorer.md`, `verifier.md`, `.claude/agents`). The operator finalized this story on 2026-12-23, so its goal and criteria are as they stood.
  - A strategic run has no story role, but it hands work to the explorer and the verifier too. Once the template ships no copy, it finds them only if `subAgents` passes both generated definitions. T-4243 does so, for a role whose tools hold `Agent`, and denies only sub-agents that have a role file, as agreed on TH-1533.
  - `verifier.md` changed in S-1069. Criterion 2's "today's" is the file as it stands when the story runs.
  - The template's two files are under `.claude/`, so removing them waits for the operator's `allow` while `auto-approve` is off (T-4244).
- Checked again later on 2026-12-29 by planner-S-1001, at `edac01e15`. S-1070 changed only wording in `flai/cmd/guard.go` and `harness_test.go`, so the tasks, layers, touches, and `after` stand. T-4243 gains two points:
  - `flai serve` tells only a story's agent which sub-agents the project turned off, so a strategic run gets both, turned off or not, as agreed on TH-1533 (ADR-0372 §4).
  - The adapter reads the sub-agents' files itself, through the manifest at `Request.Root`.
- Touches, all files:
  - `flai/internal/roles/roles.go`, `roles_test.go`, `story.go`, `story_test.go`, `definition.go`, `definition_test.go`, `baseline.go`, `baseline_test.go`, `baseline/explore.md`, `baseline/verify.md`, `baseline/story.md`: layout. Parsing, generation, and the embedded baselines; the story role's sub-agent list. `story.go`, `story_test.go`, and `baseline/story.md` do not exist yet: S-0998 writes them.
  - The template's and this repository's `design/workflows/roles/explore.md`, `verify.md`, and `story.md`: design (criteria 2 and 3).
  - `flai/internal/harness/adapters.go`, `harness_test.go`: layout. `subAgents`, `claudeCodeRoles`, and `readDefinition`.
  - `flai/internal/harness/harness.go`: layout. S-1069 added `verifierOff`, which tells the agent to review the diff itself (ADR-0405 §7). It must hold too when the story role names no verifier (T-4243).
  - `flai/internal/serve/orchestrate_test.go`, `agents_test.go`: layout. The first expects the orchestrator refused without `.claude/agents/verifier.md`; the second expects no `--agents` with the verifier turned off. Neither holds once the definitions are generated and passed (T-4243).
  - `flai/internal/guard/writes.go`, `writes_test.go`: layout. `ReadOnlyAgents` and `builtinRoleTools`.
  - `flai/cmd/guard.go`: layout. Its help says a sub-agent is read-only by its `.claude/agents/<agent_type>.md`, which criterion 6 changes.
  - `flai/cmd/role.go`, `role_test.go`, `flai/internal/check/check_roles.go`, `flai/internal/check/roles_test.go`: layout. `flai role definition --write`, `agentCopies`, and their tests.
  - `docs/users/flai-reference.md`: layout. It is generated from the commands' help by `make flai-reference`, and `reference_test.go` fails while it is stale; the help of `flai guard` and of `flai role definition` both change.
  - `docs/operators/settings.md`: co-change (18%). Its row for `agent.roles.<name>.model` says the model goes over the one the definition in `.claude/agents/` names (T-4268). The flag index there does not change, since no flag is added.
  - `template/root/.claude/agents/explorer.md`, `verifier.md`, `.claude/agents/explorer.md`, `verifier.md`: declared by the epic; removed from the template, made links here.
  - `design/workflows/roles/README.md` and its template copy, `design/system/workflow-agents.md`, `docs/users/flai.md`: design and docs (criterion 8). Its own README section.
  - `design/conventions/delegation.md`: design, found by the search for `.claude/agents`. Its project addition says the definitions there are copies of the template's, which this story ends (T-4245). The template's copy has no such line.
  - `design/system/flai-cli.md`: co-change. § Commands says what `flai role definition --write` writes.
  - `template/CHANGELOG.md`: co-change. The template gains two role files and drops two definitions.
  - `design/system/agent-context.md`, `design/system/agent-adapters.md`, `docs/operators/index.md`: layout, found by the static files' names. Each says the explorer and the verifier are static `.claude/agents` files, or that the operator links only the strategic roles.
  - Left out from `flai touches suggest`: `design/system/strategic-agents.md` (8%), which says a strategic session gets the explorer and the verifier in `--agents`, and that stays true; the dashboard, workflow, and convention documents (4% to 11%), and the serve, manifest, and MCP files (3% to 4%), which no criterion changes.
  - Left out on purpose:
    - `flai/internal/hostapi/hostapi.go` `ProjectRoles`, which lists `roles.Baseline` on the dashboard. T-4241 makes `Load` set the sub-agent roles aside from the strategic roles, as S-0998's T-4228 does for the story role, so the dashboard's list, the strategic launcher, and `roles.reserved` need no change.
    - `flai/internal/serve/agents_start.go` and `flai/internal/pilot/run.go`, which give a strategic role its own file. The adapter reads the sub-agents' files itself.
    - `flai/internal/pilot/run_test.go`, `flai/internal/harness/container_test.go`, and `flai/internal/serve/container_test.go` and `role_test.go`. They write only the strategic roles' definitions, and those that read `--agents` look one up by name, so two more entries there break none.
    - `flai/cmd/guard_test.go` and `flai/internal/guard/guard_test.go`, which write their own read-only `verifier.md`, and the generated one is read-only too.
    - `flai/internal/context/strategic_test.go`, `flai/internal/protected/protected_test.go`, and `flai/internal/mcpserver/permission_test.go`, which name the files only as examples of a path or a role.
    - The accepted ADRs that name them, which are immutable.
- `after`: S-0998. This story reads the story role file, `baseline/story.md`, and its parser, `flai/internal/roles/story.go`, which S-0998 writes, and adds the sub-agent list to both. S-0998 itself waits for S-0997, whose ADR fixes the format this story's sub-agent files follow, so S-0997 is not named again.
- Tasks: T-4241 (the parser), then T-4242 (the baseline files it parses), then T-4243 (generation, the adapter, and the guard read them), then T-4244 (the command, the check, and the template's copies), then T-4245 and T-4268 together (the documents, no path in common). All six stand.
- Forecast 1h47m, as `flai forecast` gives it for size 54 (118 s per unit over 197 done feature stories in the large band). It was 1h45m before the one touch added. Delivery 2027-01-02T18:37Z is the playout of flai, which counts no wait for the operator.
- Cost of delay 157.35 USD a week: its 1h47m of the 17h forecast over the eleven open stories, of the 1500 USD a week E-0040 costs (`time_lost_per_cycle: 10h`, decided on TH-1527).
