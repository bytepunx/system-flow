---
id: S-1084
type: story
nature: improvement
title: The settings panels and the editors link every artifact ID in flai's answers, refusals, and check findings
status: backlog
parent: E-0044
owner: agent
created: 2026-12-29T22:00:18Z
updated: 2026-12-29T23:43:13Z
transitions: []
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/components/AgentsPanel.svelte.test.ts, flaiover/src/lib/components/StrategicSettings.svelte, flaiover/src/lib/components/StrategicSettings.svelte.test.ts, flaiover/src/lib/components/AssistantSettings.svelte, flaiover/src/lib/components/AssistantSettings.svelte.test.ts, flaiover/src/lib/components/DeploySettings.svelte, flaiover/src/lib/components/DeploySettings.svelte.test.ts, flaiover/src/lib/components/NotifySettings.svelte, flaiover/src/lib/components/NotifySettings.svelte.test.ts, flaiover/src/lib/components/HarnessesPanel.svelte, flaiover/src/lib/components/HarnessesPanel.svelte.test.ts, flaiover/src/lib/components/PromptEditor.svelte, flaiover/src/lib/components/PromptEditor.svelte.test.ts, flaiover/src/lib/components/DocEditor.svelte, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/components/ItemEditor.svelte, flaiover/src/lib/components/ItemEditor.svelte.test.ts, flaiover/src/lib/components/NewAdrForm.svelte, flaiover/src/lib/components/NewAdrForm.svelte.test.ts, flaiover/src/lib/components/explorer/ExampleList.svelte, flaiover/src/lib/components/explorer/ExampleList.svelte.test.ts]
after: [S-1049]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
draft: true
forecast:
  duration: 45m
  delivery: 2026-12-30T13:21:00Z
  basis: "Its own forecast of 45m; 25th in the pull order with an in-progress limit of 4, behind S-1014, S-1067, S-1080, S-0241, S-1068, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1055, S-1081, S-1082 and S-1083."
  by: flai
  at: 2026-12-29T23:43:13Z
---
# S-1084 The settings panels and the editors link every artifact ID in flai's answers, refusals, and check findings

## Goal

A save from a settings panel or an editor runs `flai check`, and its refusal or finding often names the story, the thread, or the ADR it is about. The panels and the editors draw that text as plain text. Each links every ID it names, through S-1049's `LogText`.

## Acceptance criteria

- [ ] The settings panels link the IDs in flai's answer and refusal: `SettingsPanel`, `StoryAgentsPage`, `AgentsPanel`, `StrategicSettings`, `AssistantSettings`, `DeploySettings`, `NotifySettings`, and `HarnessesPanel`, with the reason beside each field a save refused and each check's detail.
- [ ] The editors link the IDs in flai's refusal, its reason for a read-only document, and each check finding's message: `PromptEditor`, `DocEditor`, `ItemEditor`, `NewAdrForm`, and `explorer/ExampleList`.
- [ ] A finding that is a button leading to its line stays a button with text, since a link cannot sit inside it.
- [ ] Each changed component's test finds a link for an ID in a refusal or a finding, and a text with no ID reads as it did.

## Tasks

- T-4643 The settings panels link the IDs in flai's answers and refusals
- T-4644 The editors link the IDs in flai's refusals and check findings

## Notes

Found on 2026-12-29, when planner-E-0044 planned the epic again: E-0043 and the review page's own stories (S-1064, S-1066, S-1075) landed after the inventory of 2026-12-22. These places were not in its tables, though outcome 2 names a refusal's text.

The new item form's and the proposal form's findings are S-1050's, which changes the lines beside them. `HostProcesses`, `HostAddresses`, `HostFlaiBanner`, and the ops images and klusters pages stay as they are: their errors speak of ports, images, services, and Docker, and name no item.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| The eight settings panels and their tests | Criteria 1 and 4. Layout: the explorer's finds, each a `said` or `reason` in plain braces. |
| The five editors and their tests | Criteria 2, 3, and 4. Layout: the explorer's finds; each draws `flai check`'s findings. |

`SettingsPanel`, `DocEditor`, and `ExampleList` are S-1054's too, for the story in a claim check and in a branch name: other lines, and a trial merge judges the overlap.

Not taken: `lib/settings.ts` (co-change), whose words stay strings; the components' examples files, since no prop changes. No folder touch.

Tasks and layers: a chain of two, since both change flaiover (D-0732).

`after`: S-1049. This story reads its `LogText.svelte`, which links IDs.

Figures:

- Forecast 45m, lowered from `flai forecast`'s 1h3m (124 s per unit over size 30). It counts 26 touches, but each component draws a string it already holds through a component that exists, with one assertion beside it. Delivery is flai's, which moves it with the pull order.
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator.
