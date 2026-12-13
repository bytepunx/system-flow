---
id: T-4045
type: task
nature: feature
title: "Write the AssistantSettings component: the assistant's manifest settings and its harness and model with a link to the Agents settings page"
status: done
parent: S-0956
owner: alex
created: 2026-12-11T19:17:03Z
updated: 2026-12-13T01:45:56Z
transitions:
  - to: ready
    at: 2026-12-13T01:40:08Z
    by: agent-S-0956
  - to: in-progress
    at: 2026-12-13T01:40:08Z
    by: agent-S-0956
  - to: done
    at: 2026-12-13T01:45:56Z
    by: agent-S-0956
stream: S-0956
tags: [dashboard]
touches: [flaiover/src/lib/components/AssistantSettings.svelte, flaiover/src/lib/components/AssistantSettings.svelte.test.ts, design/components/flaiover/src/lib/components/AssistantSettings.examples.json, flaiover/src/lib/agents.ts, flaiover/src/lib/agents.test.ts, flaiover/src/lib/components/AgentsPanel.svelte.test.ts]
after: [T-4044]
usage:
  source: log
  seconds: 348
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 74
      output: 22453
      cache_read: 4939665
      cache_write: 120488
      cost: 2.182
---
# T-4045 Write the AssistantSettings component: the assistant's manifest settings and its harness and model with a link to the Agents settings page

## Work

Write `AssistantSettings.svelte`: the setting `flai manifest set` holds for the assistant on its own, `assistant.agent.enabled`, saved through `/api/settings` with `kind: manifest` as `StrategicSettings` saves, and its harness and model, read from `settings.get` as the Agents settings page reads them, shown with a link to that page, `/settings/agents#assistant`. Every input is disabled while the `settings` host action is off, saying so with the command.

The Agents settings page (S-0949) has no tile for the assistant, so the link would name a page that does not set it: add the assistant to `agents.ts`'s built-in agents, its block `assistant.agent`, its page `/workflow/assistant`.

Add the component's examples. Waits for T-4044: both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732).

## Done when

Tests cover the settings shown, a save, the read-only state, and the assistant's tile in `agents.ts`; the examples check passes; and the flaiover tiers pass under `flai test` on the files.

## Notes
