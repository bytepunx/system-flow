---
id: T-4045
type: task
nature: feature
title: "Write the AssistantSettings component: the assistant's manifest settings and its harness and model with a link to the Agents settings page"
status: backlog
parent: S-0956
owner: alex
created: 2026-12-11T19:17:03Z
updated: 2026-12-11T19:17:03Z
transitions: []
stream: S-0956
tags: [dashboard]
touches: [flaiover/src/lib/components/AssistantSettings.svelte, flaiover/src/lib/components/AssistantSettings.svelte.test.ts, design/components/flaiover/src/lib/components/AssistantSettings.examples.json]
---
# T-4045 Write the AssistantSettings component: the assistant's manifest settings and its harness and model with a link to the Agents settings page

## Work

Write `AssistantSettings.svelte`: the settings `flai manifest set` holds for the assistant, through `StrategicSettings` as the other agents' pages use it, and its harness and model shown with a link to the Agents settings page that sets them; every input disabled while the `settings` host action is off, with the command. Add its examples. First layer, beside T-4044, with no file in common.

## Done when

Tests cover the settings shown, a save, and the read-only state, the examples check passes, and the flaiover tiers pass under `flai test` on the files.

## Notes
