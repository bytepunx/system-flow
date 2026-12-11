---
id: T-3998
type: task
nature: improvement
title: Remove the Providers section and settings.provider from the dashboard
status: backlog
parent: S-0945
owner: alex
created: 2026-12-11T19:13:03Z
updated: 2026-12-11T19:13:03Z
transitions: []
stream: S-0945
tags: [dashboard]
touches: [flaiover/src/lib/server/agent.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/settings.test.ts, flaiover/src/lib/settingspages.ts, flaiover/src/lib/settingspages.test.ts, flaiover/src/lib/components/AgentFields.svelte]
after: [T-3997]
---
# T-3998 Remove the Providers section and settings.provider from the dashboard

## Work

Take `settings.provider` out of the dashboard's method allow-list in `flaiover/src/lib/server/agent.ts`, the `providers` section out of the Agents page (`SettingsPanel.svelte`, `settingspages.ts`) and its kind out of `settings.ts`, and the provider field out of `AgentFields.svelte`, so the dashboard neither shows nor calls what T-3997 removed. Waits for T-3997, whose removal it follows.

## Done when

The flaiover tiers pass under `flai test` on the changed files, and no test or page names a provider.

## Notes
