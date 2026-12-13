---
id: S-0949
type: story
nature: feature
title: The Agents settings page lists every agent of the project in a rail with its harness and model, and sets each one's harness, model, and options
status: done
parent: E-0038
owner: alex
created: 2026-12-11T19:09:51Z
updated: 2026-12-12T23:24:46Z
transitions:
  - to: ready
    at: 2026-12-12T19:09:54Z
    by: alex
  - to: in-progress
    at: 2026-12-12T22:13:27Z
    by: agent-S-0949
  - to: review
    at: 2026-12-12T23:22:48Z
    by: agent-S-0949
  - to: done
    at: 2026-12-12T23:24:46Z
    by: orchestrator
tags: [dashboard]
topics: [agents, harness, settings]
touches: [flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/components/AgentsPanel.svelte.test.ts, flaiover/src/lib/agents.ts, flaiover/src/lib/agents.test.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settingspages.ts, flaiover/src/lib/settingspages.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/settings.test.ts, design/components/flaiover/src/lib/components/AgentsPanel.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/system/flai-cli.md, design/system/strategic-agents.md, docs/users/flai.md, design/issues/I-0471-the-mcp-server-s-flai-falls-behind-a-fresh-flai-publish-again-so-its-test-and.md, design/issues/summary.md]
after: [S-0944]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4176
  priced_by: harness
  turns:
    - day: 2026-12-12
      ceremony: 5
      hand_edits: 1
      work: 75
  subagents:
    - type: general-purpose
      runs: 3
      calls: 179
      cost: 10.2083
      last: 2026-12-12T23:13:56Z
  models:
    - model: claude-opus-5-5
      input: 540
      output: 220068
      cache_read: 47572619
      cache_write: 865912
      cost: 19.2252
  strategic:
    - kind: orchestrator
      seconds: 132
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 33
          output: 1035
          cache_read: 1147069
          cache_write: 117414
          cost: 0.6332
        - model: claude-sonnet-5-5
          input: 9
          output: 2745
          cache_read: 133638
          cache_write: 38796
          cost: 0.1378
cost_of_delay:
  value: 44.76
  by: system-flow
  at: 2026-12-12T07:33:20Z
forecast:
  duration: 41m
  delivery: 2026-12-12T23:23:00Z
  basis: "Its own forecast of 41m; 2nd in the pull order with an in-progress limit of 2, behind S-0935, S-0948 and S-0954."
  by: flai
  at: 2026-12-12T21:51:20Z
finalized:
  by: orchestrator
  at: 2026-12-11T19:21:57Z
---
# S-0949 The Agents settings page lists every agent of the project in a rail with its harness and model, and sets each one's harness, model, and options

## Goal

The Agents settings page today is a default agent form, a Providers section, and a read-only Planning again section, and each strategic agent's harness and model is set on its own page. Make it the one place where the operator sees and sets which agents the project runs and on what: a vertical rail with a tile for each agent of the project, and for the selected agent only its enablement, its harness, chosen from the project's harnesses by name, its model and version, and its command-line options. Everything else an agent has is on its own page under the rail's Agents group.

## Acceptance criteria

- [x] The rail has a tile for each agent of the project: the story's agent, the explorer, the verifier, the planner, the orchestrator, the analyzer, the curator, and each role a role file defines, each showing whether it is enabled, its model and version, and its harness's name, or that it uses the project's default.
- [x] Right-clicking a tile, or long-pressing it on touch, opens a menu that enables or disables the agent.
- [x] The selected agent's pane sets its enablement, its harness from a list of the project's harnesses by name, its model, and its options one `key=value` a line, and saves through `flai manifest set`; a disabled harness is listed but marked, and a refusal is said beside its field.
- [x] The pane links to the agent's own page where it has one, and the Planning again section is gone from this page.
- [x] Every change needs the `settings` host action for the project, and the page says so and names the command while it is off.
- [x] `design/system/flaiover-dashboard.md` and the Agents section of `docs/users/flaiover.md` describe the page.

## Tasks
- T-4013 Work out the Agents page's model: a tile per agent with its enablement, model, and harness, and the manifest keys each change sets
- T-4014 Build the AgentsPanel on /settings/agents: the rail of agent tiles, the enable menu, and the pane for harness, model, and options
- T-4015 Describe the Agents settings page in the dashboard design and the user guide

## Notes

Criterion 3, as built: every enablement, and every field of the planner, orchestrator, analyzer, curator, and a role, saves through `flai manifest set`. `flai manifest set` has no key for the default agent's harness, model, or options, so the story agent's, explorer's, and verifier's fields save through the host write `settings.default_agent`. That runs `flai agent set --replace` on the same `agent` block of `system-flow.yaml`, as the Story agent page does. Adding catalog keys to flai for them was left out of this dashboard-only story.

This story writes the Agents section of `docs/users/flaiover.md` and its paragraph in `design/system/flaiover-dashboard.md`. The Providers section is removed with the providers themselves, by the story that folds them into harnesses. New agents, the assistant and the workflow agents, add their tiles in their own stories.

### Planning

Touches, and where each came from:

- `flaiover/src/lib/agents.ts` and its test: layout, a new model of the agents beside `settings.ts` (T-4013).
- `flaiover/src/lib/settings.ts` and its test: layout, the changes the page sends (T-4013).
- `flaiover/src/lib/components/AgentsPanel.svelte` and its test and examples, `AgentFields.svelte`, `SettingsPanel.svelte` and its test (its `default-agent` and `planning` sections are the Agents page today), `settingspages.ts` and its test, `flaiover/src/routes/api/settings/+server.ts`: layout (T-4014). It reuses `PageSidebar` and `Menu`, unchanged.
- `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`: the criteria name them (T-4015).
- Left out: flai's documents `flai touches suggest` ranks first for these seeds, which this dashboard-only story does not change.

`after`: S-0944. The tiles and the pane read each agent's harness name and `enabled` and the project's harnesses from `settings.get`, and save the `enabled` keys of the `flai manifest set` catalog, all of which S-0944 adds.

Figures:

- Forecast 41m, its delivery kept current by flai serve with the pull order: `flai forecast` as given on 2026-12-12, 116 s per unit of size over 167 done feature stories on claude-opus-5-5 in the large band, times size 21. Kept.
- Cost of delay 44.76 USD a week: `flai cod`, the 41m share of E-0038's 500 USD a week penalty over 7h38m forecast for its 10 open stories without inputs, recomputed on 2026-12-12 after S-0952 was cancelled (the operator deferred the testing and close-out agents on TH-1464). Kept as computed.

### Accepted by the orchestrator

- Verified: 0aed055cc0e0ca1c97ba10d28c90b2013e3b1c49
- At: 2026-12-12T23:24:46Z

Verdict: pass — the diff meets all six criteria at 0aed055, the criterion-3 deviation matches the Notes and design text, and every changed file is under the story's touches.
- 1: flaiover/src/lib/agents.ts, flaiover/src/lib/agents.test.ts, flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/components/AgentsPanel.svelte.test.ts, design/components/flaiover/src/lib/components/AgentsPanel.examples.json
- 2: flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/components/AgentsPanel.svelte.test.ts, flaiover/src/lib/agents.ts
- 3: flaiover/src/lib/agents.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/agents.test.ts, flaiover/src/lib/settings.test.ts, flaiover/src/lib/components/AgentsPanel.svelte.test.ts
- 4: flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/settingspages.ts, flaiover/src/lib/settingspages.test.ts
- 5: flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/components/AgentsPanel.svelte.test.ts
- 6: design/system/flaiover-dashboard.md, docs/users/flaiover.md
