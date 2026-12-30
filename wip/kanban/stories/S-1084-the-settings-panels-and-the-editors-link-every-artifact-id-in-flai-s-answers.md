---
id: S-1084
type: story
nature: improvement
title: The settings panels and the editors link every artifact ID in flai's answers, refusals, and check findings
status: backlog
parent: E-0044
owner: agent
created: 2026-12-29T22:00:18Z
updated: 2026-12-30T06:08:05Z
transitions: []
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/components/AgentsPanel.svelte.test.ts, flaiover/src/lib/components/StrategicSettings.svelte, flaiover/src/lib/components/StrategicSettings.svelte.test.ts, flaiover/src/lib/components/AssistantSettings.svelte, flaiover/src/lib/components/AssistantSettings.svelte.test.ts, flaiover/src/lib/components/DeploySettings.svelte, flaiover/src/lib/components/DeploySettings.svelte.test.ts, flaiover/src/lib/components/NotifySettings.svelte, flaiover/src/lib/components/NotifySettings.svelte.test.ts, flaiover/src/lib/components/HarnessesPanel.svelte, flaiover/src/lib/components/HarnessesPanel.svelte.test.ts, flaiover/src/lib/components/PromptEditor.svelte, flaiover/src/lib/components/PromptEditor.svelte.test.ts, flaiover/src/lib/components/DocEditor.svelte, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/components/ItemEditor.svelte, flaiover/src/lib/components/ItemEditor.svelte.test.ts, flaiover/src/lib/components/NewAdrForm.svelte, flaiover/src/lib/components/NewAdrForm.svelte.test.ts, flaiover/src/lib/components/explorer/ExampleList.svelte, flaiover/src/lib/components/explorer/ExampleList.svelte.test.ts, flaiover/src/lib/components/LogText.svelte, flaiover/src/lib/components/LogText.svelte.test.ts, design/components/flaiover/src/lib/components/LogText.examples.json, flaiover/src/lib/components/IdLink.svelte, flaiover/src/lib/components/IdLink.svelte.test.ts, design/components/flaiover/src/lib/components/IdLink.examples.json, flaiover/src/lib/components/LogLink.svelte, flaiover/src/lib/components/LogLink.svelte.test.ts, design/components/flaiover/src/lib/components/LogLink.examples.json, flaiover/src/routes/design/+page.svelte, flaiover/src/routes/design/design.svelte.test.ts, flaiover/src/lib/idlinks.ts, flaiover/src/lib/idlinks.test.ts, design/system/flaiover-dashboard.md]
after: [S-1049, S-1083]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 374
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 52
          output: 36750
          cache_read: 8196824
          cache_write: 385203
          cost: 5.4562
    - kind: orchestrator
      seconds: 115
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 28
          output: 183
          cache_read: 1016938
          cache_write: 252740
          cost: 1.5863
forecast:
  duration: 1h20m
  delivery: 2026-12-30T22:34:00Z
  basis: "Its own forecast of 1h20m; 24th in the pull order with an in-progress limit of 4, behind S-1014, S-1081, S-0241, S-1068, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1055, S-1082 and S-1083."
  by: flai
  at: 2026-12-30T05:44:02Z
finalized:
  by: alex
  at: 2026-12-30T06:08:05Z
---
# S-1084 The settings panels and the editors link every artifact ID in flai's answers, refusals, and check findings

## Goal

A save from a settings panel or an editor runs `flai check`, and its refusal or finding often names the story, the thread, or the ADR it is about. The panels and the editors draw that text as plain text. Each links every ID it names, through S-1049's `LogText`.

## Acceptance criteria

- [ ] The settings panels link the IDs in flai's answer and refusal: `SettingsPanel`, `StoryAgentsPage`, `AgentsPanel`, `StrategicSettings`, `AssistantSettings`, `DeploySettings`, `NotifySettings`, and `HarnessesPanel`, with the reason beside each field a save refused and each check's detail. So do why the settings, the sub-projects, or the agents could not be read, a shared path check's error and warnings, and a harness check's fix and warnings. The Projects section's text, which is about other projects, stays text.
- [ ] The editors link the IDs in flai's refusal, its reason for a read-only document, and each check finding's message: `PromptEditor`, `DocEditor`, `ItemEditor`, `NewAdrForm`, and `explorer/ExampleList`. So do why a document, an item, or the prompt could not be read or linted, and why a saved prompt was not committed. The design page links the IDs in why the design system, its guidance, its token file, the proposals, a proposal's design system, or the epics could not be read, in why the token file could not be saved, and in each finding's message.
- [ ] A finding that is a button leading to its line stays a button with text, since a link cannot sit inside it. An ID directly before or after `...` stays text, as one beside `…` does.
- [ ] Each link this story adds, to an item or to a log, opens in a new tab, so the form beside it keeps what was typed.
- [ ] Each changed component's test finds a link for an ID in a refusal or a finding, and a text with no ID reads as it did.

## Tasks

- T-4643 The settings panels link the IDs in flai's answers and refusals
- T-4644 The editors link the IDs in flai's refusals and check findings

## Notes

Found on 2026-12-29, when planner-E-0044 planned the epic again: E-0043 and the review page's own stories (S-1064, S-1066, S-1075) landed after the inventory of 2026-12-22. These places were not in its tables, though outcome 2 names a refusal's text.

The new item form's and the proposal form's findings are S-1050's, which changes the lines beside them. `HostProcesses`, `HostAddresses`, `HostFlaiBanner`, and the ops images and klusters pages stay as they are: their errors speak of ports, images, services, and Docker, and name no item.

### Planning

Revisited by planner-S-1084 on 2026-12-30, against main at `fd420e2b9`. The two tasks and two layers hold. What the code says about the plan, with the changes to the criteria and the tasks approved on TH-1742:

- A refusal shows beside text not yet saved. Most settings panels, `PromptEditor`, and the explorer keep no draft, and the edit page discards the document editor's draft when it is left, so a link that replaces the page loses what was typed. The links open in a new tab, as S-1054's beside the same editors do.
- The Projects section of `SettingsPanel` shows flai's words on other projects, whose IDs would open this project's items. It stays text.
- flai cuts the line a markdown finding quotes to 30 characters with `...` (`ellipsify` in `flai/internal/mdlint/rules.go`), so an ID in it may be cut. S-1083's rule covers only `…`.
- The design page draws a refused token save and five read errors as plain text, and no other story lists them.
- Only `DocEditor`'s lint findings are buttons. `PromptEditor`'s are list items.
- A refusal for a host action is drawn by `Refusal`, which is S-1083's.

Not settled here: some settings refusals cite system-flow's own ADRs, whose links would open the wrong ADR or none in another project. That is TH-1740.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| The eight settings panels and their tests | Declared. Criteria 1 and 5. Layout: each draws flai's answer, a reason, or an error in plain braces. |
| The five editors and their tests | Declared. Criteria 2, 3, and 5. Layout: each draws `flai check`'s findings. |
| `LogText.svelte`, `IdLink.svelte`, `LogLink.svelte`, their tests, and their examples files | Criterion 4, approved on TH-1742. S-1048 makes `IdLink` and its files, and `LogLink.svelte.test.ts` is new. |
| `routes/design/+page.svelte` and `design.svelte.test.ts` | Criterion 2, approved on TH-1742. Layout: its token save's refusal and its read errors. |
| `lib/idlinks.ts` and its test | Criterion 3, approved on TH-1742. S-1048 makes both, and S-1083 writes the rule this story widens. |
| `design/system/flaiover-dashboard.md` | Approved on TH-1742, and co-change (19%). S-1083's paragraph `Cut IDs`, and one of its own on the new tab, under S-1048's section. |

`SettingsPanel`, `DocEditor`, `ExampleList`, and the design page are S-1054's too, for the story in a claim check, in a branch name, and of a proposal, and `NewAdrForm` is S-1053's, for its pickers: other lines, and a trial merge judges the overlap. The branches of S-1014, S-1067, and S-1078 change none of these files.

Not taken from co-change: `lib/settings.ts` (30%), whose words stay strings; `docs/users/flaiover.md` (22%), since S-1048 writes the user guide's paragraph; `NewItemForm.svelte` (12%), which is S-1050's; the server, route, and flai files, since no answer changes. Not taken from layout: the panels' and the editors' examples files, since their props do not change. No folder touch.

Tasks and layers: a chain of two, T-4643, then T-4644, since both change flaiover (D-0732), and T-4644 uses the new-tab prop T-4643 adds.

`after`:

- S-1049: this story reads its `LogText.svelte`, which links IDs.
- S-1083: this story reads its rule on cut IDs in `splitIds` and its paragraph `Cut IDs`, and widens both.

Figures:

- Forecast 1h20m, lowered from `flai forecast`'s 1h34m (124 s per unit over size 45), and raised from 45m. The 13 components and the design page draw about 50 of flai's texts between them. The other 12 files carry one optional prop with its examples, a short rule, and two paragraphs. Done flaiover-only stories of a smaller size took 31m to 59m of agent time (S-1066, S-1022, S-1032, S-1020).
- Delivery 2026-12-30T16:20Z: flai's 16:34Z for 1h34m, moved by the 14m less. It was 15:31Z before S-1083 joined `after`. flai moves it with the pull order.
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator.
