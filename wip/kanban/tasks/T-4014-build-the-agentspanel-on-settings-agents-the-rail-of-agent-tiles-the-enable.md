---
id: T-4014
type: task
nature: feature
title: "Build the AgentsPanel on /settings/agents: the rail of agent tiles, the enable menu, and the pane for harness, model, and options"
status: in-progress
parent: S-0949
owner: alex
created: 2026-12-11T19:14:26Z
updated: 2026-12-12T22:27:59Z
transitions:
  - to: ready
    at: 2026-12-12T22:27:58Z
    by: agent-S-0949
  - to: in-progress
    at: 2026-12-12T22:27:59Z
    by: agent-S-0949
stream: S-0949
tags: [dashboard]
touches: [flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/components/AgentsPanel.svelte.test.ts, flaiover/src/lib/components/AgentFields.svelte, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settingspages.ts, flaiover/src/lib/settingspages.test.ts, flaiover/src/routes/api/settings/+server.ts, design/components/flaiover/src/lib/components/AgentsPanel.examples.json]
after: [T-4013]
---
# T-4014 Build the AgentsPanel on /settings/agents: the rail of agent tiles, the enable menu, and the pane for harness, model, and options

## Work

Write `AgentsPanel.svelte` on `PageSidebar`: a tile per agent from T-4013's model with its enabled mark, model, and harness; `Menu` by right-click or long-press to enable or disable it; and the selected agent's pane, its enablement, a harness list by name with disabled ones marked, its model, and its options one `key=value` a line through `AgentFields.svelte`, saved through `flai manifest set` with a refusal beside its field, and a link to its own page where it has one. Make it the Agents page in `settingspages.ts`, replacing the default agent and Planning again sections of `SettingsPanel.svelte`. Add its examples. Waits for T-4013, whose model it renders.

## Done when

`AgentsPanel.svelte.test.ts` covers the tiles, the menu, a save, a refusal, and the read-only state; the examples check passes; and the flaiover tiers pass under `flai test` on the files.

## Notes
