---
id: T-4643
type: task
nature: improvement
title: The settings panels link the IDs in flai's answers and refusals
status: backlog
parent: S-1084
owner: agent
created: 2026-12-29T22:00:19Z
updated: 2026-12-29T22:00:19Z
transitions: []
stream: S-1084
tags: [dashboard]
touches: [flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/components/AgentsPanel.svelte.test.ts, flaiover/src/lib/components/StrategicSettings.svelte, flaiover/src/lib/components/StrategicSettings.svelte.test.ts, flaiover/src/lib/components/AssistantSettings.svelte, flaiover/src/lib/components/AssistantSettings.svelte.test.ts, flaiover/src/lib/components/DeploySettings.svelte, flaiover/src/lib/components/DeploySettings.svelte.test.ts, flaiover/src/lib/components/NotifySettings.svelte, flaiover/src/lib/components/NotifySettings.svelte.test.ts, flaiover/src/lib/components/HarnessesPanel.svelte, flaiover/src/lib/components/HarnessesPanel.svelte.test.ts]
---
# T-4643 The settings panels link the IDs in flai's answers and refusals

## Work

Criteria 1 and 4. It waits for nothing in this story; the story waits for S-1049's `LogText`.

- Draw each panel's `said` text, its action's refusal, and the reason beside a field with `LogText`, and each harness check's detail in `HarnessesPanel`. Keep each one's role, tone, and test id.
- `StoryAgentsPage` uses `LogText` already; only its `said` line and its `Not saved` reasons change.

## Done when

- Each test finds a link for an ID in a refused save, and a passed save's words with no ID read as they did.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.
