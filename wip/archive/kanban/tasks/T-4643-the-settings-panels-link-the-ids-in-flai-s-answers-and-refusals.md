---
id: T-4643
type: task
nature: improvement
title: The settings panels link the IDs in flai's answers and refusals
status: done
parent: S-1084
owner: agent
created: 2026-12-29T22:00:19Z
updated: 2026-12-30T11:42:09Z
transitions:
  - to: ready
    at: 2026-12-30T11:31:01Z
    by: agent-S-1084
  - to: in-progress
    at: 2026-12-30T11:31:02Z
    by: agent-S-1084
  - to: done
    at: 2026-12-30T11:42:09Z
    by: agent-S-1084
stream: S-1084
tags: [dashboard]
touches: [flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/components/AgentsPanel.svelte.test.ts, flaiover/src/lib/components/StrategicSettings.svelte, flaiover/src/lib/components/StrategicSettings.svelte.test.ts, flaiover/src/lib/components/AssistantSettings.svelte, flaiover/src/lib/components/AssistantSettings.svelte.test.ts, flaiover/src/lib/components/DeploySettings.svelte, flaiover/src/lib/components/DeploySettings.svelte.test.ts, flaiover/src/lib/components/NotifySettings.svelte, flaiover/src/lib/components/NotifySettings.svelte.test.ts, flaiover/src/lib/components/HarnessesPanel.svelte, flaiover/src/lib/components/HarnessesPanel.svelte.test.ts, flaiover/src/lib/components/LogText.svelte, flaiover/src/lib/components/LogText.svelte.test.ts, design/components/flaiover/src/lib/components/LogText.examples.json, flaiover/src/lib/components/IdLink.svelte, flaiover/src/lib/components/IdLink.svelte.test.ts, design/components/flaiover/src/lib/components/IdLink.examples.json, flaiover/src/lib/components/LogLink.svelte, flaiover/src/lib/components/LogLink.svelte.test.ts, design/components/flaiover/src/lib/components/LogLink.examples.json]
usage:
  source: log
  seconds: 667
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 558
      output: 27485
      cache_read: 3095026
      cache_write: 245349
      cost: 2.7933
    - model: claude-sonnet-5-6
      input: 60
      output: 26205
      cache_read: 1887835
      cache_write: 304791
      cost: 1.2129
---
# T-4643 The settings panels link the IDs in flai's answers and refusals

## Work

Criteria 1, 4, and 5. It waits for nothing in this story; the story waits for S-1049's `LogText`.

- First, the new tab. `LogText`, `IdLink`, and `LogLink` each take one optional prop, off by default, that opens the link in a new tab. `LogText` passes it on to the other two. Every page that does not give it stays as it is. Each component's examples file gains an example with the prop set.
- Draw each panel's `said` text, its action's refusal, and the reason beside a field with `LogText` and that prop. Keep each one's role, tone, and test id.
- `SettingsPanel`: also why the settings or the sub-projects could not be read, and a shared path check's error and warnings. `AgentsPanel`: also why the agents could not be read. `HarnessesPanel`: each check's detail and fix, a failed check's reason beside its field, and a test's warnings.
- `StoryAgentsPage` uses `LogText` already; only its `said` line and its `Not saved` reasons change.
- `SettingsPanel`'s Projects section stays text, its answers included: it is about other projects, whose IDs would open this project's items. The shared `result` snippet draws those answers too, so it must tell the section apart.
- A refusal for a host action is drawn by `Refusal`, which S-1083 changes. Leave it as it is.
- E-0044's Notes: one line under `#### Cannot hold a link: left as text`, saying that the Projects section stays text, and why. Write it through flai, with `item_edit`.

## Done when

- Each test finds a link for an ID in a refused save, and a passed save's words with no ID read as they did.
- Tests also cover a refused field, a failed harness check, a save that could not reach flai, and an ID in the Projects section, which stays text.
- Tests of `LogText`, `IdLink`, and `LogLink` find a link that opens in a new tab with the prop, and one that does not without it.
- E-0044's Notes say why the Projects section stays text.
- `flai test` on the changed paths passes, `components.examples` included.

## Notes

Drafted by planner-E-0044. Changed by planner-S-1084 on 2026-12-30, as approved on TH-1742.
