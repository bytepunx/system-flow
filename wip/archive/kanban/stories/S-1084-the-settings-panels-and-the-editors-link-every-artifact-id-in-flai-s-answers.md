---
id: S-1084
type: story
nature: improvement
title: The settings panels and the editors link every artifact ID in flai's answers, refusals, and check findings
status: done
parent: E-0044
owner: agent
created: 2026-12-29T22:00:18Z
updated: 2026-12-30T12:23:53Z
transitions:
  - to: ready
    at: 2026-12-30T10:11:44Z
    by: alex
  - to: in-progress
    at: 2026-12-30T11:30:34Z
    by: agent-S-1084
  - to: review
    at: 2026-12-30T12:18:48Z
    by: agent-S-1084
  - to: validate
    at: 2026-12-30T12:22:50Z
    by: flai
  - to: done
    at: 2026-12-30T12:23:53Z
    by: orchestrator
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/components/AgentsPanel.svelte.test.ts, flaiover/src/lib/components/StrategicSettings.svelte, flaiover/src/lib/components/StrategicSettings.svelte.test.ts, flaiover/src/lib/components/AssistantSettings.svelte, flaiover/src/lib/components/AssistantSettings.svelte.test.ts, flaiover/src/lib/components/DeploySettings.svelte, flaiover/src/lib/components/DeploySettings.svelte.test.ts, flaiover/src/lib/components/NotifySettings.svelte, flaiover/src/lib/components/NotifySettings.svelte.test.ts, flaiover/src/lib/components/HarnessesPanel.svelte, flaiover/src/lib/components/HarnessesPanel.svelte.test.ts, flaiover/src/lib/components/PromptEditor.svelte, flaiover/src/lib/components/PromptEditor.svelte.test.ts, flaiover/src/lib/components/DocEditor.svelte, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/components/ItemEditor.svelte, flaiover/src/lib/components/ItemEditor.svelte.test.ts, flaiover/src/lib/components/NewAdrForm.svelte, flaiover/src/lib/components/NewAdrForm.svelte.test.ts, flaiover/src/lib/components/explorer/ExampleList.svelte, flaiover/src/lib/components/explorer/ExampleList.svelte.test.ts, flaiover/src/lib/components/LogText.svelte, flaiover/src/lib/components/LogText.svelte.test.ts, design/components/flaiover/src/lib/components/LogText.examples.json, flaiover/src/lib/components/IdLink.svelte, flaiover/src/lib/components/IdLink.svelte.test.ts, design/components/flaiover/src/lib/components/IdLink.examples.json, flaiover/src/lib/components/LogLink.svelte, flaiover/src/lib/components/LogLink.svelte.test.ts, design/components/flaiover/src/lib/components/LogLink.examples.json, flaiover/src/routes/design/+page.svelte, flaiover/src/routes/design/design.svelte.test.ts, flaiover/src/lib/idlinks.ts, flaiover/src/lib/idlinks.test.ts, design/system/flaiover-dashboard.md, flaiover/src/lib/components/design/ProposalCompare.svelte, flaiover/src/lib/components/design/ProposalCompare.svelte.test.ts, design/issues/I-0601-a-save-or-a-shared-path-check-on-the-dashboard-s-settings-pages-says-nothing.md, design/issues/summary.md, docs/users/flaiover.md]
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
  source: log
  seconds: 2901
  priced_by: harness
  turns:
    - day: 2026-12-30
      ceremony: 1
      work: 53
  subagents:
    - type: general-purpose
      runs: 2
      calls: 19
      cost: 2.2736
      last: 2026-12-30T11:43:10Z
    - type: verifier
      runs: 3
      calls: 27
      cost: 1.2129
      last: 2026-12-30T12:17:50Z
  models:
    - model: claude-opus-5-6
      input: 1893
      output: 93268
      cache_read: 10502850
      cache_write: 832583
      cost: 9.4789
    - model: claude-sonnet-5-6
      input: 60
      output: 26205
      cache_read: 1887835
      cache_write: 304791
      cost: 1.2129
  strategic:
    - kind: planner
      seconds: 550
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 82
          output: 52463
          cache_read: 11602270
          cache_write: 668358
          cost: 8.7169
    - kind: orchestrator
      seconds: 419
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 60
          output: 404
          cache_read: 2212440
          cache_write: 491486
          cost: 3.3823
        - model: claude-sonnet-5-6
          input: 29
          output: 145
          cache_read: 1114652
          cache_write: 186958
          cost: 0.6861
forecast:
  duration: 1h20m
  delivery: 2026-12-30T13:09:00Z
  basis: "Its own forecast of 1h20m; 3rd in the pull order with an in-progress limit of 4, behind S-1052, S-1053, S-1054, S-0241 and S-1014."
  by: flai
  at: 2026-12-30T11:30:28Z
finalized:
  by: alex
  at: 2026-12-30T06:08:05Z
evidence:
  - criterion: "The settings panels link the IDs in flai's answer and refusal: `SettingsPanel`, `StoryAgentsPage`, `AgentsPanel`, `StrategicSettings`, `AssistantSettings`, `DeploySettings`, `NotifySettings`, and `HarnessesPanel`, with the reason beside each field a save refused and each check's detail. So do why the settings, the sub-projects, or the agents could not be read, a shared path check's error and warnings, and a harness check's fix and warnings. The Projects section's text, which is about other projects, stays text."
    commit: 3149503ae5a1b53b06c90699be7eb1a4c238c123
    files: [flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/components/StrategicSettings.svelte, flaiover/src/lib/components/AssistantSettings.svelte, flaiover/src/lib/components/DeploySettings.svelte, flaiover/src/lib/components/NotifySettings.svelte, flaiover/src/lib/components/HarnessesPanel.svelte]
    test: "Each panel's .svelte.test.ts, among them SettingsPanel's 'links them in a shared path check's error and warnings' and 'keeps them text in the Projects section'; close-out S-1084-20261230T121746Z passed, reusing the flaiover tier of S-1084-20261230T120659Z"
    by: agent-S-1084
    at: 2026-12-30T12:18:35Z
  - criterion: "The editors link the IDs in flai's refusal, its reason for a read-only document, and each check finding's message: `PromptEditor`, `DocEditor`, `ItemEditor`, `NewAdrForm`, and `explorer/ExampleList`. So do why a document, an item, or the prompt could not be read or linted, and why a saved prompt was not committed. The design page links the IDs in why the design system, its guidance, its token file, the proposals, a proposal's design system, or the epics could not be read, in why the token file could not be saved, and in each finding's message."
    commit: 3149503ae5a1b53b06c90699be7eb1a4c238c123
    files: [flaiover/src/lib/components/PromptEditor.svelte, flaiover/src/lib/components/DocEditor.svelte, flaiover/src/lib/components/ItemEditor.svelte, flaiover/src/lib/components/NewAdrForm.svelte, flaiover/src/lib/components/explorer/ExampleList.svelte, flaiover/src/lib/components/design/ProposalCompare.svelte, flaiover/src/routes/design/+page.svelte]
    test: "Each editor's .svelte.test.ts, ProposalCompare.svelte.test.ts, and design.svelte.test.ts, among them PromptEditor's 'links them in why a saved prompt was not committed'; the flaiover tier of the close-out passed"
    by: agent-S-1084
    at: 2026-12-30T12:18:35Z
  - criterion: "A finding that is a button leading to its line stays a button with text, since a link cannot sit inside it. An ID directly before or after `...` stays text, as one beside `…` does."
    commit: 3149503ae5a1b53b06c90699be7eb1a4c238c123
    files: [flaiover/src/lib/components/DocEditor.svelte, flaiover/src/lib/idlinks.ts]
    test: "DocEditor.svelte.test.ts 'keeps a lint finding a button with text, since a button can hold no link' and the '...' cases of idlinks.test.ts; the flaiover tier of the close-out passed"
    by: agent-S-1084
    at: 2026-12-30T12:18:35Z
  - criterion: Each link this story adds, to an item or to a log, opens in a new tab, so the form beside it keeps what was typed.
    commit: 3149503ae5a1b53b06c90699be7eb1a4c238c123
    files: [flaiover/src/lib/components/LogText.svelte, flaiover/src/lib/components/IdLink.svelte, flaiover/src/lib/components/LogLink.svelte]
    test: "The newTab tests of LogText, IdLink, and LogLink, and each component's test that its link has target _blank and the text typed stays; the flaiover tier of the close-out passed"
    by: agent-S-1084
    at: 2026-12-30T12:18:35Z
  - criterion: Each changed component's test finds a link for an ID in a refusal or a finding, and a text with no ID reads as it did.
    commit: 3149503ae5a1b53b06c90699be7eb1a4c238c123
    files: [flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, flaiover/src/lib/components/AgentsPanel.svelte.test.ts, flaiover/src/lib/components/StrategicSettings.svelte.test.ts, flaiover/src/lib/components/AssistantSettings.svelte.test.ts, flaiover/src/lib/components/DeploySettings.svelte.test.ts, flaiover/src/lib/components/NotifySettings.svelte.test.ts, flaiover/src/lib/components/HarnessesPanel.svelte.test.ts, flaiover/src/lib/components/PromptEditor.svelte.test.ts, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/components/ItemEditor.svelte.test.ts, flaiover/src/lib/components/NewAdrForm.svelte.test.ts, flaiover/src/lib/components/explorer/ExampleList.svelte.test.ts, flaiover/src/lib/components/design/ProposalCompare.svelte.test.ts, flaiover/src/routes/design/design.svelte.test.ts]
    test: "Each file holds a test that finds the link and one that a text with no ID has none, as the verifier's review of the diff confirmed; the flaiover tier of the close-out passed"
    by: agent-S-1084
    at: 2026-12-30T12:18:35Z
---
# S-1084 The settings panels and the editors link every artifact ID in flai's answers, refusals, and check findings

## Goal

A save from a settings panel or an editor runs `flai check`, and its refusal or finding often names the story, the thread, or the ADR it is about. The panels and the editors draw that text as plain text. Each links every ID it names, through S-1049's `LogText`.

## Acceptance criteria

- [x] The settings panels link the IDs in flai's answer and refusal: `SettingsPanel`, `StoryAgentsPage`, `AgentsPanel`, `StrategicSettings`, `AssistantSettings`, `DeploySettings`, `NotifySettings`, and `HarnessesPanel`, with the reason beside each field a save refused and each check's detail. So do why the settings, the sub-projects, or the agents could not be read, a shared path check's error and warnings, and a harness check's fix and warnings. The Projects section's text, which is about other projects, stays text.
- [x] The editors link the IDs in flai's refusal, its reason for a read-only document, and each check finding's message: `PromptEditor`, `DocEditor`, `ItemEditor`, `NewAdrForm`, and `explorer/ExampleList`. So do why a document, an item, or the prompt could not be read or linted, and why a saved prompt was not committed. The design page links the IDs in why the design system, its guidance, its token file, the proposals, a proposal's design system, or the epics could not be read, in why the token file could not be saved, and in each finding's message.
- [x] A finding that is a button leading to its line stays a button with text, since a link cannot sit inside it. An ID directly before or after `...` stays text, as one beside `…` does.
- [x] Each link this story adds, to an item or to a log, opens in a new tab, so the form beside it keeps what was typed.
- [x] Each changed component's test finds a link for an ID in a refusal or a finding, and a text with no ID reads as it did.

## Tasks

- T-4643 The settings panels link the IDs in flai's answers and refusals
- T-4644 The editors link the IDs in flai's refusals and check findings

## Notes

Found on 2026-12-29, when planner-E-0044 planned the epic again: E-0043 and the review page's own stories (S-1064, S-1066, S-1075) landed after the inventory of 2026-12-22. These places were not in its tables, though outcome 2 names a refusal's text.

The new item form's and the proposal form's findings are S-1050's, which changes the lines beside them. `HostProcesses`, `HostAddresses`, `HostFlaiBanner`, and the ops images and klusters pages stay as they are: their errors speak of ports, images, services, and Docker, and name no item.

### Planning

Revisited by planner-S-1084 on 2026-12-30, first against main at `fd420e2b9` and again at `dde75281d`. The two tasks and two layers hold. Between the two commits main changed one file this story touches, `design/system/flaiover-dashboard.md`, in rows this story does not write. What the code says about the plan, with the changes to the criteria and the tasks approved on TH-1742:

- A refusal shows beside text not yet saved. Most settings panels, `PromptEditor`, and the explorer keep no draft, and the edit page discards the document editor's draft when it is left, so a link that replaces the page loses what was typed. The links open in a new tab, as S-1054's beside the same editors do.
- The Projects section of `SettingsPanel` shows flai's words on other projects, whose IDs would open this project's items. It stays text.
- flai cuts the line a markdown finding quotes to 30 characters with `...` (`ellipsify` in `flai/internal/mdlint/rules.go`), so an ID in it may be cut. S-1083's rule covers only `…`.
- The design page draws a refused token save and five read errors as plain text, and no other story lists them.
- Only `DocEditor`'s lint findings are buttons. `PromptEditor`'s are list items.
- A refusal for a host action is drawn by `Refusal`, which is S-1083's.
- `ItemEditor` draws why an item cannot be edited, `view.reason`, as plain text. Criterion 2's reason for a read-only document covers it, though T-4644's Work names only the document's.
- `DocEditor` says why a saved document was not committed in its notice, which `DismissibleNotice` draws, so S-1049 links it. `PromptEditor` draws its own.
- `StoryAgentsPage` hands a failed reload to `AgentPage.svelte`, which draws it as plain text for each agent's page. It is not a settings answer, and stays outside this story.

Not settled here: some settings refusals cite system-flow's own ADRs, whose links would open the wrong ADR or none in another project. That is TH-1740.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| The eight settings panels and their tests | Declared. Criteria 1 and 5. Layout: each draws flai's answer, a reason, or an error in plain braces. |
| The five editors and their tests | Declared. Criteria 2, 3, and 5. Layout: each draws `flai check`'s findings. |
| `LogText.svelte`, `IdLink.svelte`, `LogLink.svelte`, their tests, and their examples files | Criterion 4, approved on TH-1742. S-1048 makes `IdLink` and its files, and `LogLink.svelte.test.ts` is new. |
| `routes/design/+page.svelte` and `design.svelte.test.ts` | Criterion 2, approved on TH-1742. Layout: its token save's refusal and its read errors. |
| `lib/idlinks.ts` and its test | Criterion 3, approved on TH-1742. S-1048 makes both, and S-1083 writes the rule this story widens. |
| `design/system/flaiover-dashboard.md` | Approved on TH-1742. S-1083's paragraph `Cut IDs`, and one of its own on the new tab, under S-1048's section. |

`SettingsPanel`, `DocEditor`, `ExampleList`, and the design page are S-1054's too, for the story in a claim check, in a branch name, and of a proposal, and `NewAdrForm` is S-1053's, for its pickers: other lines, and a trial merge judges the overlap. Of the stories in progress, S-1014, S-1048, S-1086, and S-1087, only S-1048 claims files of this one, which it makes or describes first.

Not taken from co-change: `docs/users/flaiover.md` (60%), since S-1048 writes the user guide's paragraph; `design/system/flai-cli.md` (31%), `docs/users/flai.md` (29%), `docs/operators/index.md` (21%), and the other flai, workflow, and template files, since no flai behaviour or setting changes; `lib/settings.ts` (5%), whose words stay strings; the server, route, and flai files, since no answer changes. Not taken from layout: the panels' and the editors' examples files, since their props do not change. No folder touch.

Tasks and layers: a chain of two, T-4643, then T-4644, since both change flaiover (D-0732), and T-4644 uses the new-tab prop T-4643 adds.

`after`:

- S-1049: this story reads its `LogText.svelte`, which links IDs.
- S-1083: this story reads its rule on cut IDs in `splitIds` and its paragraph `Cut IDs`, and widens both.

Figures:

- Forecast 1h20m, kept below `flai forecast`'s 1h59m (158 s per unit over size 45). flai's figure rests on three stories, S-1075, S-1078, and S-1085. The last two changed scripts, Go code, and policy documents, and wrote no Svelte. Here 13 components and the design page draw about 50 of flai's texts between them, and the other 12 files carry one optional prop with its examples, a short rule, and two paragraphs. Done flaiover-only stories of a smaller size took 31m to 59m of agent time (S-1066, S-1022, S-1032, S-1020).
- Delivery 2026-12-30T23:03Z, as flai puts it for 1h20m behind the stories ahead in the pull order. For its own 1h59m it says 2026-12-31T00:21Z. flai moves it with the pull order.
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator.
- 2026-12-30T12:22:50Z: moved to validate: approved by orchestrator at 2026-12-30T12:21:49Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 3149503ae5a1b53b06c90699be7eb1a4c238c123
- Lane: S-1084-20261230T122251Z
- Enqueued verified: 3149503ae5a1b53b06c90699be7eb1a4c238c123
- At: 2026-12-30T12:23:53Z

Verdict: pass, all 5 criteria met, verified at 3149503ae5a1b53b06c90699be7eb1a4c238c123

- 1: flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/components/StrategicSettings.svelte, flaiover/src/lib/components/AssistantSettings.svelte, flaiover/src/lib/components/DeploySettings.svelte, flaiover/src/lib/components/NotifySettings.svelte, flaiover/src/lib/components/HarnessesPanel.svelte
- 2: flaiover/src/lib/components/PromptEditor.svelte, flaiover/src/lib/components/DocEditor.svelte, flaiover/src/lib/components/ItemEditor.svelte, flaiover/src/lib/components/NewAdrForm.svelte, flaiover/src/lib/components/explorer/ExampleList.svelte, flaiover/src/lib/components/design/ProposalCompare.svelte, flaiover/src/routes/design/+page.svelte, flaiover/src/routes/design/design.svelte.test.ts
- 3: flaiover/src/lib/components/DocEditor.svelte, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/idlinks.ts, flaiover/src/lib/idlinks.test.ts
- 4: flaiover/src/lib/components/LogText.svelte, flaiover/src/lib/components/LogText.svelte.test.ts, flaiover/src/lib/components/IdLink.svelte, flaiover/src/lib/components/IdLink.svelte.test.ts, flaiover/src/lib/components/LogLink.svelte, flaiover/src/lib/components/LogLink.svelte.test.ts
- 5: flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, flaiover/src/lib/components/AgentsPanel.svelte.test.ts, flaiover/src/lib/components/StrategicSettings.svelte.test.ts, flaiover/src/lib/components/AssistantSettings.svelte.test.ts, flaiover/src/lib/components/DeploySettings.svelte.test.ts, flaiover/src/lib/components/NotifySettings.svelte.test.ts, flaiover/src/lib/components/HarnessesPanel.svelte.test.ts, flaiover/src/lib/components/PromptEditor.svelte.test.ts, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/components/ItemEditor.svelte.test.ts, flaiover/src/lib/components/NewAdrForm.svelte.test.ts, flaiover/src/lib/components/explorer/ExampleList.svelte.test.ts, flaiover/src/lib/components/design/ProposalCompare.svelte.test.ts, flaiover/src/routes/design/design.svelte.test.ts
