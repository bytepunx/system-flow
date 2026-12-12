---
id: S-0948
type: story
nature: feature
title: The Harnesses page lists the project's harnesses in a rail, edits one in tabs, and enables, clones, deletes, and tests it from a menu
status: in-progress
parent: E-0038
owner: alex
created: 2026-12-11T19:09:30Z
updated: 2026-12-12T21:50:07Z
transitions:
  - to: ready
    at: 2026-12-12T19:09:53Z
    by: alex
  - to: in-progress
    at: 2026-12-12T21:50:07Z
    by: agent-S-0948
tags: [dashboard]
topics: [agents, harness, settings]
touches: [flaiover/src/lib/components/HarnessesPanel.svelte, flaiover/src/lib/components/HarnessesPanel.svelte.test.ts, flaiover/src/lib/harnesses.ts, flaiover/src/lib/harnesses.test.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settingspages.ts, flaiover/src/lib/settingspages.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/settings.test.ts, flaiover/src/routes/api/settings/+server.ts, flaiover/src/lib/server/agent.ts, flaiover/e2e/harnesses.e2e.ts, design/components/flaiover/src/lib/components/HarnessesPanel.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [S-0944, S-0946, S-0947]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 875
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-12
      work: 18
  subagents:
    - type: general-purpose
      runs: 1
      calls: 56
      cost: 3.0919
      last: 2026-12-12T21:51:33Z
  models:
    - model: claude-opus-5-5
      input: 152
      output: 840
      cache_read: 10498073
      cache_write: 438141
      cost: 4.3851
  strategic:
    - kind: orchestrator
      seconds: 9
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 19
          cache_read: 122099
          cache_write: 28968
          cost: 0.0528
cost_of_delay:
  value: 49.13
  by: system-flow
  at: 2026-12-12T07:33:20Z
forecast:
  duration: 45m
  delivery: 2026-12-12T22:44:00Z
  basis: "Its own forecast of 45m; 1st in the pull order with an in-progress limit of 2, behind S-0935."
  by: flai
  at: 2026-12-12T21:49:43Z
finalized:
  by: orchestrator
  at: 2026-12-11T19:21:56Z
---
# S-0948 The Harnesses page lists the project's harnesses in a rail, edits one in tabs, and enables, clones, deletes, and tests it from a menu

## Goal

The Harnesses page today is one long scroll of a block per adapter type, for the host's settings. Rebuild it around the project's named harnesses: a vertical rail with a tile per harness, and the selected harness's settings in tabs, one per group of settings, so the operator manages each harness without scrolling past the others. From the rail the operator adds a harness, and a right-click menu on a tile enables or disables it, clones it, or deletes it when no agent uses it. A Test button checks the harness's settings and shows each problem beside the field that fixes it.

## Acceptance criteria

- [ ] The rail lists every harness of the project, `Claude Code (Default)` among them, each tile showing its name, whether it is enabled, and the agents using it as a count over the project's agents, such as `3/5`, with a tooltip naming those agents.
- [ ] Selecting a tile shows its settings in tabs, one per group the harness's type takes, such as General, Program, Permissions, Container, and Provider, with Save, and the page keeps the selected tile and tab in its address.
- [ ] Right-clicking a tile, or long-pressing it on touch, opens a menu with Enable or Disable, Clone, which asks for the new name, and Delete, which is disabled with the reason while any agent uses the harness and asks before it removes one.
- [ ] Add harness takes a name and a type, and a refused name or setting is said beside its field.
- [ ] Test runs `settings.harness_test` and shows each check's outcome, and a failed check's reason beside the field it names.
- [ ] Every change needs the `settings` host action for the project, and the page says so and names the command while it is off.
- [ ] `design/system/flaiover-dashboard.md` and the Harnesses section of `docs/users/flaiover.md` describe the page.

## Tasks
- T-4010 Work out the Harnesses page's model: tiles with usage, tab groups per harness type, and the changes it sends
- T-4011 Build the HarnessesPanel: the rail of harness tiles, the tabbed pane, Add harness, the tile menu, and Test
- T-4012 Walk the Harnesses page end to end and describe it in the dashboard design and the user guide

## Notes

This story writes the Harnesses section of `docs/users/flaiover.md` and its paragraph in `design/system/flaiover-dashboard.md`; the agents page's rework writes the Agents section.

### Planning

Touches, and where each came from:

- `flaiover/src/lib/harnesses.ts` and its test: layout, a new model beside `settings.ts` (T-4010).
- `flaiover/src/lib/settings.ts` and its test, `flaiover/src/routes/api/settings/+server.ts`, `flaiover/src/lib/server/agent.ts`: layout. The settings kinds, their route, and the host method allow-list `settings.harness_test` joins (T-4010).
- `flaiover/src/lib/components/HarnessesPanel.svelte` and its test and examples, `SettingsPanel.svelte` and its test (its `agent` section is the Harnesses page today), `settingspages.ts` and its test: layout (T-4011). It reuses `PageSidebar` and `Menu`, unchanged.
- `flaiover/e2e/harnesses.e2e.ts`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`: the criteria and the e2e folder's layout (T-4012).
- Left out: flai's documents `flai touches suggest` ranks first for these seeds, and `flai/internal/hostapi/writes.go`, which this dashboard-only story does not change.

`after`:

- S-0944: the tiles read each harness's `used_by` and the project's agents from `settings.get`, which S-0944 adds; S-0944 reads S-0943's named harnesses, so this story reads both on main.
- S-0946: Test calls the host method `settings.harness_test` S-0946 adds, and the Provider tab shows the fields S-0945 adds, which S-0946 waits for.
- S-0947: the pane's tabs are the shared `Tabs` component S-0947 writes.

Figures:

- Forecast 45m, its delivery kept current by flai serve with the pull order: `flai forecast` as given on 2026-12-12, 116 s per unit of size over 167 done feature stories on claude-opus-5-5 in the large band, times size 23. Kept.
- Cost of delay 49.13 USD a week: `flai cod`, the 45m share of E-0038's 500 USD a week penalty over 7h38m forecast for its 10 open stories without inputs, recomputed on 2026-12-12 after S-0952 was cancelled (the operator deferred the testing and close-out agents on TH-1464). Kept as computed.
