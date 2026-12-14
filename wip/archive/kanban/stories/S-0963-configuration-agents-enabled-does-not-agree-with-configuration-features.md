---
id: S-0963
type: story
nature: feature
title: Configuration/Agents enabled does not agree with Configuration/Features
status: done
owner: alex
created: 2026-12-14T20:18:54Z
updated: 2026-12-14T21:29:10Z
transitions:
  - to: ready
    at: 2026-12-14T20:18:55Z
    by: alex
  - to: in-progress
    at: 2026-12-14T20:28:10Z
    by: agent-S-0963
  - to: review
    at: 2026-12-14T21:27:28Z
    by: agent-S-0963
  - to: done
    at: 2026-12-14T21:29:10Z
    by: orchestrator
tags: [dashboard, cli]
touches: [flaiover/src, flai/cmd, flai/internal/config/usedby.go, flai/internal/hostapi/writes_actions.go, docs/operators/settings.md, docs/users/flaiover.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/components/flaiover/src/lib/components/AgentPage.examples.json, design/components/flaiover/src/lib/components/StoryAgentsPage.examples.json, design/adrs/0375-an-agent-s-enabled-on-the-dashboard-s-agents-page-is-the-one-switch-for-it-it.md, design/adrs/README.md, design/components/flaiover/src/lib/components/AnalyzerPanel.examples.json, design/components/flaiover/src/lib/components/OrchestratorPanel.examples.json, design/components/flaiover/src/lib/components/PlannerPanel.examples.json]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3570
  priced_by: harness
  turns:
    - day: 2026-12-14
      ceremony: 3
      work: 64
  subagents:
    - type: explorer
      runs: 1
      calls: 19
      cost: 0.0714
      last: 2026-12-14T20:28:53Z
    - type: general-purpose
      runs: 3
      calls: 190
      cost: 11.5442
      last: 2026-12-14T20:55:28Z
  models:
    - model: claude-haiku-5-5
      input: 40
      output: 16662
      cache_read: 1307946
      cache_write: 114130
      cost: 0.0714
    - model: claude-opus-5-5
      input: 540
      output: 191812
      cache_read: 48242021
      cache_write: 999464
      cost: 19.5268
  strategic:
    - kind: planner
      seconds: 18
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 10
          output: 3660
          cache_read: 945006
          cache_write: 30597
          cost: 0.507
    - kind: orchestrator
      seconds: 115
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 24
          output: 232
          cache_read: 874885
          cache_write: 126161
          cost: 0.3543
        - model: claude-sonnet-5-5
          input: 6
          output: 56
          cache_read: 46003
          cache_write: 41433
          cost: 0.0739
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: alex
    at: 2026-12-14T20:18:54Z
  value: 25
  by: planner-S-0963
  at: 2026-12-14T20:35:18Z
forecast:
  duration: 1h30m
  delivery: 2026-12-14T21:59:00Z
  basis: "flai forecast's 30m (117 s per unit of size, size 15) raised to 1h30m for three tasks across Go and Svelte with their tests, docs, and a close-out that runs the integration and smoke tiers; from the start at 20:29Z."
  by: planner-S-0963
  at: 2026-12-14T20:35:18Z
---
# S-0963 Configuration/Agents enabled does not agree with Configuration/Features

## Goal

I noticed that the Assistant agent shows as enabled in the Configuration/Agents panel, even if the Features pane does not have the assistant agent ticked. In this case, going to Flow/Assistant says it's not enabled.

All agent's `enabled` setting through the Configuration/Agents should be authoritative and the Features page should no longer have boxes for turning on agents in a separate spot. Use only Configuration/Agents to determine which agents are turned on or off.

## Acceptance criteria
- [x] The Features page no longer controls which agents are enabled.
- [x] All agents being enabled or not is controlled from the Configuration/Agents page

## Tasks
- T-4073 settings.get names the host action that gates each agent and whether it is on
- T-4074 The Agents page turns each agent on or off, host action and all, and the Features page lists no agent's action
- T-4079 The Workflow agent pages say an agent is on only when its Agents page tile does, and send the operator there to turn it on

## Notes

### Planning

Planned by planner-S-0963 on 2026-12-14, after the story's agent had started it and written T-4073 and T-4074.

Why the two pages disagree: an agent starts only while its host action is on (the Features page's boxes, kept in the host configuration) and its block in `system-flow.yaml` is not `enabled: false`. The Agents page's tile reads the block alone (`agentTiles` in `flaiover/src/lib/agents.ts`); the Assistant page and the Workflow agent pages read the host action alone. The tasks keep both gates and make the Agents page the one control for them, as T-4073 and T-4074 say.

Touches, and where each came from:

- `flaiover/src` and `flai/cmd`: declared by the operator, kept. Both stay folders because the story may add tests or helpers there that no task can name yet; the tasks' file touches narrow them in the story's claim.
- `flai/internal/config/usedby.go`, `flai/internal/config/usedby_test.go`, `flai/internal/hostapi/writes_actions.go`: layout, from T-4073. `settings.get`'s agents are built by `AgentUses` in `usedby.go`, and the host actions and the defined roles' actions are listed in `writes_actions.go`.
- `docs/operators/settings.md`, `design/system/flai-cli.md`: co-change (9% and 12% of the commits that changed the declared folders) and design, from T-4073.
- `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md`: co-change (7% and 10%) and design: § Settings, § Features, § Agents, and the assistant's and agents' pages describe what changes.
- The four `design/components/flaiover/src/lib/components/*.examples.json`: layout. They are the examples of `AgentsPanel`, `AssistantSettings`, `AgentPage`, and `StoryAgentsPage`, which `flai check` keeps in step with their props (`components.examples`).

Forecast: flai's figure was 8m on the declared touches and 30m once the touches above were written, at 117 s per unit of size over 177 done feature stories on this model, for a size of 15 (2 criteria, 13 touches). The size undercounts the work: three tasks across a host API field in Go, two dashboard pages, three Workflow page components, their tests and docs, and a close-out that runs the integration and smoke tiers for a change under `flai/`. Set to 1h30m, about 30 minutes a task, from the start at 2026-12-14T20:29:00Z.

Cost of delay: 25 USD a week, as `flai cod` gives it from the operator's input, 10m lost per 168h cycle at 150 USD an hour. It stands unadjusted: nothing in the story gives a reason to change the operator's figure.

No `after`: the story reads no other story's output.

### Accepted by the orchestrator

- Verified: f410b6bf6916aaabee0fdd6ea6cb1dd8d77952c7
- At: 2026-12-14T21:29:10Z

Verdict: pass. The Features page lists no agent's host action and the Agents page controls enabled for every agent, at f410b6bf6916aaabee0fdd6ea6cb1dd8d77952c7.
- 1: flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settings.ts, flai/cmd/serve_view.go, flai/cmd/serve_view_test.go, flai/internal/config/usedby.go, flai/internal/hostapi/writes_actions.go
- 2: flaiover/src/lib/agents.ts, flaiover/src/lib/agents.test.ts, flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/components/AgentsPanel.svelte.test.ts, flaiover/src/lib/components/AssistantSettings.svelte, flaiover/src/routes/assistant/+page.svelte, flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/RolePage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/routes/workflow/planner/+page.svelte, flaiover/src/routes/workflow/orchestrator/+page.svelte, flaiover/src/routes/workflow/analyzer/+page.svelte, flaiover/src/routes/workflow/assistant/+page.svelte
