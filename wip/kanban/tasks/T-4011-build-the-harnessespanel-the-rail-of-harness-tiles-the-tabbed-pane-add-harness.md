---
id: T-4011
type: task
nature: feature
title: "Build the HarnessesPanel: the rail of harness tiles, the tabbed pane, Add harness, the tile menu, and Test"
status: in-progress
parent: S-0948
owner: alex
created: 2026-12-11T19:14:08Z
updated: 2026-12-12T22:05:25Z
transitions:
  - to: ready
    at: 2026-12-12T22:05:20Z
    by: agent-S-0948
  - to: in-progress
    at: 2026-12-12T22:05:20Z
    by: agent-S-0948
stream: S-0948
tags: [dashboard]
touches: [flaiover/src/lib/components/HarnessesPanel.svelte, flaiover/src/lib/components/HarnessesPanel.svelte.test.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settingspages.ts, flaiover/src/lib/settingspages.test.ts, design/components/flaiover/src/lib/components/HarnessesPanel.examples.json, flaiover/src/routes/api/settings/settings.test.ts]
after: [T-4010]
---
# T-4011 Build the HarnessesPanel: the rail of harness tiles, the tabbed pane, Add harness, the tile menu, and Test

## Work

Write `HarnessesPanel.svelte` on `PageSidebar` (the rail, a tile per harness with its name, enabled mark, and `used/total` with a tooltip), S-0947's `Tabs` (the selected harness's groups, with Save), `Menu` opened by right-click or long-press (Enable or Disable, Clone asking for the name, Delete disabled with its reason while in use and asking first), Add harness, and Test showing each check's outcome beside its field; every input disabled while the `settings` action is off, with the command. Replace the `agent` section of `SettingsPanel.svelte` with it on `/settings/harnesses` (`settingspages.ts`). Add its examples. Waits for T-4010, whose model it renders.

## Done when

`HarnessesPanel.svelte.test.ts` covers the tiles, the tabs, each menu action, a refusal beside its field, the test's outcomes, and the read-only state; the examples check passes; and the flaiover tiers pass under `flai test` on the files.

## Notes
