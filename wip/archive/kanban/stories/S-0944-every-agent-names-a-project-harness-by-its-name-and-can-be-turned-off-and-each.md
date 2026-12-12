---
id: S-0944
type: story
nature: feature
title: Every agent names a project harness by its name and can be turned off, and each harness says which agents use it
status: done
parent: E-0038
owner: alex
created: 2026-12-11T19:08:18Z
updated: 2026-12-12T21:49:42Z
transitions:
  - to: ready
    at: 2026-12-11T21:44:08Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-12T19:09:32Z
    by: agent-S-0944
  - to: review
    at: 2026-12-12T21:47:21Z
    by: agent-S-0944
  - to: done
    at: 2026-12-12T21:49:42Z
    by: orchestrator
tags: [cli]
topics: [agents, harness, settings]
touches: [design/adrs/README.md, flai/internal/manifest/agent.go, flai/internal/manifest/agent_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/internal/check/check_layout.go, flai/internal/check/providers_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, flai/internal/serve/role.go, flai/internal/serve/role_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go, flai/cmd/serve_harness.go, flai/cmd/serve_actions_test.go, template/root/system-flow.yaml.tmpl, design/system/project-manifest.md, docs/operators/settings.md, docs/users/flai.md, design/adrs/0372-an-agent-names-a-project-harness-by-its-name-an-adapter-type-still-resolving.md, docs/users/flai-reference.md, flai/cmd/agent_test.go, flai/cmd/manifest_test.go, flai/internal/check/analysis_test.go, flai/internal/check/digest_agent_test.go, flai/internal/check/hostchecks.go, flai/internal/check/orchestration_test.go, flai/internal/check/planning_test.go, flai/internal/hostapi/writes_test.go, flai/internal/manifest/manifest_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/workitem/store_test.go, flai/internal/config/config.go, flai/internal/config/config_test.go, flai/cmd/serve_agent.go, flai/internal/harness/adapters.go, flai/internal/serve/agents.go, flai/internal/serve/agents_harness.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_restart.go, flai/internal/serve/analyze.go, flai/internal/serve/budget.go, flai/internal/serve/commit.go, flai/internal/serve/curate.go, flai/internal/serve/default_agent_test.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/plan.go, flai/internal/serve/restart.go, flai/internal/serve/start.go, flai/cmd/serve_harness_test.go, flai/cmd/serve_view.go, flai/cmd/serve_view_test.go, flai/internal/config/usedby.go, flai/internal/config/usedby_test.go, flai/internal/hostapi/hostapi.go, design/issues/I-0470-a-named-harness-of-type-container-is-not-seen-as-container-by-the-checks-the.md, design/issues/summary.md, flai/cmd/new_test.go, flai/cmd/import_test.go]
after: [S-0943]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 9505
  priced_by: harness
  turns:
    - day: 2026-12-12
      ceremony: 5
      work: 102
  subagents:
    - type: general-purpose
      runs: 3
      calls: 206
      cost: 15.9509
      last: 2026-12-12T20:23:22Z
  models:
    - model: claude-opus-5-5
      input: 5551
      output: 234382
      cache_read: 48102496
      cache_write: 2450953
      cost: 28.4383
  strategic:
    - kind: orchestrator
      seconds: 143
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 42
          output: 312
          cache_read: 1753432
          cache_write: 184809
          cost: 0.6808
        - model: claude-sonnet-5-5
          input: 6
          output: 31
          cache_read: 46128
          cache_write: 35498
          cost: 0.0689
cost_of_delay:
  value: 61.14
  by: system-flow
  at: 2026-12-12T07:33:19Z
forecast:
  duration: 56m
  delivery: 2026-12-12T20:17:00Z
  basis: "Its own forecast of 56m; 1st in the pull order with an in-progress limit of 2, with nothing ahead of it."
  by: flai
  at: 2026-12-12T19:09:06Z
finalized:
  by: orchestrator
  at: 2026-12-11T19:25:45Z
---
# S-0944 Every agent names a project harness by its name and can be turned off, and each harness says which agents use it

## Goal

An agent's `harness` in `system-flow.yaml` names an adapter type today, and every agent flai can start is on unless its host action is off. Let every agent the project configures name one of the project's harnesses by its name, such as `Claude Code (Default)`, and carry `enabled`, so the operator picks per agent which harness, model, and options it runs on and whether it runs at all. The agents are the project's default agent (a story's agent) and its `explore` and `verify` roles, the planner, the orchestrator, the analyzer, the curator, and each role a role file defines. Each harness then reports the agents that use it, so that a harness in use cannot be removed and the dashboard can show `3/5` with who they are.

## Acceptance criteria

- [x] An ADR records that an agent's `harness` names a project harness, how a name equal to an adapter type (`claude-code`, `command`, `container`, `opencode`) still resolves for a manifest written before it, and what `enabled: false` does to each agent's start.
- [x] The manifest accepts a harness name with spaces and capitals, and `flai check` reports an agent whose harness the host does not list for the project, as a warning that names the Harnesses page and the command.
- [x] `flai serve` starts each agent on the harness its name resolves to, refuses an agent whose harness is disabled with a reason that names the harness, and starts nothing for an agent with `enabled: false`, saying so in the run's reason.
- [x] `settings.get` gives each harness `used_by`, the agents that name it, and the count of the project's agents, and `flai serve agent harness remove` refuses a harness any agent names, listing them.
- [x] The template's `system-flow.yaml` names `harness: Claude Code (Default)` for its default agent.
- [x] `design/system/project-manifest.md`, `docs/operators/settings.md`, and `docs/users/flai.md` describe the agent's `harness` by name and `enabled`.

## Tasks
- T-3989 Write the ADR for an agent that names a project harness and can be turned off
- T-3990 Let the manifest's agents name a harness with spaces and capitals and carry enabled, and check each name against the project's harnesses
- T-3991 Start each agent on the harness its name resolves to, refuse a disabled harness, and start nothing for a disabled agent
- T-3992 Give each harness the agents that use it in settings.get, and refuse to remove a harness an agent names
- T-3993 Name Claude Code (Default) in the template's manifest and describe an agent's harness by name and enabled in the manifest design and the guides

## Notes

This story writes the paragraph on an agent's harness and `enabled` in `design/system/project-manifest.md` and `docs/operators/settings.md`; the story that folds providers into harnesses writes the provider paragraphs there.

### Planning

Touches, and where each came from:

- `flai/internal/manifest/agent.go`, `agent_test.go`, `manifest.go`, `manifest_roles.go`, `settings.go`, `settings_test.go`: layout. `Agent`, `Role`, `harnessPattern`, `With`, the strategic and defined roles' agent blocks, and the `flai manifest set` catalog live there (T-3990).
- `flai/internal/check/check_layout.go`, `flai/internal/check/providers_test.go`: layout. The host-configuration checks of agents and providers are there (T-3990).
- `flai/internal/serve/agents_start.go`, `agents_test.go`, `role.go`, `role_test.go`, `flai/internal/harness/harness.go`, `harness_test.go`: layout. Where a story's and a role's agent is started and its adapter chosen (T-3991).
- `flai/internal/hostapi/settings.go`, `settings_test.go`, `flai/cmd/serve_harness.go`, `flai/cmd/serve_actions_test.go`: layout. `used_by` and the refused removal (T-3992).
- `template/root/system-flow.yaml.tmpl`: the criteria name it; the default agent is at its `agent:` block (T-3993).
- `design/system/project-manifest.md`, `docs/operators/settings.md`, `docs/users/flai.md`: the criteria name them (T-3993). `design/adrs/README.md`: the ADR index (T-3989).
- Left out: the hub documents `flai touches suggest` ranks first (`design/system/flai-cli.md`, `docs/operators/index.md`, `design/system/workflow.md`, `template/CHANGELOG.md`), which change with nearly every flai story.

`after`: S-0943. This story reads the named harnesses S-0943 keeps per project in the host configuration (`config.go`'s harness map, `harness.For` by name) to resolve and check an agent's harness name and to count `used_by`.

Figures:

- Forecast 56m, its delivery kept current by flai serve with the pull order: `flai forecast` as given on 2026-12-12, 116 s per unit of size over 167 done feature stories on claude-opus-5-5 in the large band, times size 29. Kept.
- Cost of delay 61.14 USD a week: `flai cod`, the 56m share of E-0038's 500 USD a week penalty over 7h38m forecast for its 10 open stories without inputs, recomputed on 2026-12-12 after S-0952 was cancelled (the operator deferred the testing and close-out agents on TH-1464). Kept as computed.

### Accepted by the orchestrator

- Verified: f8a19f28a7b0edb32dbeea6982750719f95b5205
- At: 2026-12-12T21:49:42Z

Verdict: pass. flai verify S-0944 passed every step at f8a19f28a7b0edb32dbeea6982750719f95b5205; the diff meets all six criteria.
- 1: design/adrs/0372-an-agent-names-a-project-harness-by-its-name-an-adapter-type-still-resolving.md, design/adrs/README.md
- 2: flai/internal/manifest/agent.go, flai/internal/manifest/settings.go, flai/internal/check/check_layout.go, flai/internal/check/providers_test.go
- 3: flai/internal/serve/agents_harness.go, flai/internal/serve/agents_start.go, flai/internal/harness/harness.go, flai/internal/serve/orchestrate.go, flai/internal/serve/role.go, flai/internal/serve/agents_test.go
- 4: flai/internal/config/usedby.go, flai/internal/hostapi/settings.go, flai/cmd/serve_harness.go, flai/cmd/serve_harness_test.go
- 5: template/root/system-flow.yaml.tmpl
- 6: design/system/project-manifest.md, docs/operators/settings.md, docs/users/flai.md
