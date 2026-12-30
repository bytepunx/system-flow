---
id: S-1054
type: story
nature: improvement
title: The ops, host, design, settings, editor, and merge pages link every story ID they name
status: done
parent: E-0044
owner: alex
created: 2026-12-23T05:53:21Z
updated: 2026-12-30T15:51:48Z
transitions:
  - to: ready
    at: 2026-12-30T06:09:01Z
    by: alex
  - to: in-progress
    at: 2026-12-30T08:59:43Z
    by: agent-S-1054
  - to: review
    at: 2026-12-30T09:57:54Z
    by: agent-S-1054
  - to: in-progress
    at: 2026-12-30T10:12:09Z
    by: flai
  - to: review
    at: 2026-12-30T15:47:16Z
    by: agent-S-1054
  - to: validate
    at: 2026-12-30T15:50:23Z
    by: flai
  - to: done
    at: 2026-12-30T15:51:48Z
    by: orchestrator
blocked:
  - from: 2026-12-30T15:20:20Z
    until: 2026-12-30T15:47:15Z
    reason: awaiting the operator on TH-1786
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/components/HostAgentNotice.svelte, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, flaiover/src/lib/components/HostCleanup.svelte, flaiover/src/lib/components/HostCleanup.svelte.test.ts, design/components/flaiover/src/lib/components/HostCleanup.examples.json, flaiover/src/routes/design/+page.svelte, flaiover/src/routes/design/design.svelte.test.ts, flaiover/src/lib/components/design/ProposalCompare.svelte, flaiover/src/lib/components/design/ProposalCompare.svelte.test.ts, flaiover/src/lib/components/ImportPrompt.svelte, flaiover/src/lib/components/ImportPrompt.svelte.test.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/components/DocEditor.svelte, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/components/explorer/SourcePicker.svelte, flaiover/src/lib/components/explorer/SourcePicker.svelte.test.ts, flaiover/src/lib/components/explorer/ExampleList.svelte, flaiover/src/lib/components/explorer/ExampleList.svelte.test.ts, "flaiover/src/routes/merge/[id]/+page.svelte", flaiover/src/routes/merge/merge.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [S-1048]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 5215
  priced_by: harness
  turns:
    - day: 2026-12-30
      ceremony: 13
      work: 142
  subagents:
    - type: general-purpose
      runs: 3
      calls: 107
      cost: 3.7882
      last: 2026-12-30T09:28:36Z
    - type: verifier
      runs: 3
      calls: 33
      cost: 1.5954
      last: 2026-12-30T15:33:01Z
  models:
    - model: claude-opus-5-5
      input: 3114
      output: 141306
      cache_read: 45382378
      cache_write: 1127147
      cost: 20.057
    - model: claude-sonnet-5-6
      input: 74
      output: 23798
      cache_read: 2423128
      cache_write: 445999
      cost: 1.5954
  strategic:
    - kind: planner
      seconds: 757
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 86
          output: 17143
          cache_read: 3615029
          cache_write: 90133
          cost: 1.7873
        - model: claude-opus-5-6
          input: 56
          output: 37419
          cache_read: 7534924
          cache_write: 380220
          cost: 5.1508
    - kind: orchestrator
      seconds: 488
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 60
          output: 502
          cache_read: 2412732
          cache_write: 173072
          cost: 0.9741
        - model: claude-opus-5-6
          input: 38
          output: 230
          cache_read: 1639709
          cache_write: 292415
          cost: 2.4338
        - model: claude-sonnet-5-6
          input: 24
          output: 135
          cache_read: 1054745
          cache_write: 141394
          cost: 0.6323
forecast:
  duration: 1h
  delivery: 2026-12-30T11:42:00Z
  basis: "Its own forecast of 1h; 5th in the pull order with an in-progress limit of 4, behind S-1049, S-1051, S-1089, S-1090, S-0241, S-1050, S-1052 and S-1053."
  by: flai
  at: 2026-12-30T08:58:42Z
finalized:
  by: alex
  at: 2026-12-30T06:07:52Z
evidence:
  - criterion: "`HostAgentNotice.svelte` links the story an agent was started, failed, or ended for."
    commit: 25a44e2f8c1fe9642413f317c3f8a03aefff55c1
    files: [flaiover/src/lib/components/HostAgentNotice.svelte, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts]
    test: "HostAgentNotice.svelte.test.ts finds the story link for started, failed, and ended; close-out passed at 108104748, same story files at 25a44e2f8"
    by: agent-S-1054
    at: 2026-12-30T15:47:05Z
  - criterion: "`routes/ops/deployments/+page.svelte` links the story whose deploy the limit refused, the story whose kluster job holds the lock, each story in the limit line's holding and kept-from-review lists, and the story of each kluster job it names."
    commit: 25a44e2f8c1fe9642413f317c3f8a03aefff55c1
    files: [flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts]
    test: "deployments.svelte.test.ts finds links for the refused story, lock job, holding and kept lists, and each kluster job, none for main's job; one idLinks helper, eslint clean; close-out passed at 108104748"
    by: agent-S-1054
    at: 2026-12-30T15:47:05Z
  - criterion: "`HostCleanup.svelte` links the story of a cache folder up for removal, and of each one its report lists. `SettingsPanel.svelte` links the story whose shared-path claim was checked. `ImportPrompt.svelte` links the story an import's formula made, still in its code style. A cache folder's story links in the project the folder belongs to. It stays text when the story is gone or the project's key is not known. The import's story links in the new project once that project has connected, and is text until then."
    commit: 25a44e2f8c1fe9642413f317c3f8a03aefff55c1
    files: [flaiover/src/lib/components/HostCleanup.svelte, flaiover/src/lib/components/HostCleanup.svelte.test.ts, design/components/flaiover/src/lib/components/HostCleanup.examples.json, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/components/ImportPrompt.svelte, flaiover/src/lib/components/ImportPrompt.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
    test: "HostCleanup tests: other project's key, gone story, unknown root, failed settings read; SettingsPanel claim link; ImportPrompt: text until connected, link once connected; close-out passed at 108104748"
    by: agent-S-1054
    at: 2026-12-30T15:47:05Z
  - criterion: "`routes/design/+page.svelte` links the story whose design system is read and uses the module in place of its `itemHref`. `design/ProposalCompare.svelte` links the proposal's story."
    commit: 25a44e2f8c1fe9642413f317c3f8a03aefff55c1
    files: [flaiover/src/routes/design/+page.svelte, flaiover/src/routes/design/design.svelte.test.ts, flaiover/src/lib/components/design/ProposalCompare.svelte, flaiover/src/lib/components/design/ProposalCompare.svelte.test.ts]
    test: "design.svelte.test.ts and ProposalCompare.svelte.test.ts find the story links, beside S-1084's new-tab error links; no itemHref; close-out passed at 108104748"
    by: agent-S-1054
    at: 2026-12-30T15:47:05Z
  - criterion: "`DocEditor.svelte`, `explorer/SourcePicker.svelte`, and `explorer/ExampleList.svelte` link the story ID inside the branch name `story/S-nnnn`, and the rest of the name stays text."
    commit: 25a44e2f8c1fe9642413f317c3f8a03aefff55c1
    files: [flaiover/src/lib/components/DocEditor.svelte, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/components/explorer/SourcePicker.svelte, flaiover/src/lib/components/explorer/SourcePicker.svelte.test.ts, flaiover/src/lib/components/explorer/ExampleList.svelte, flaiover/src/lib/components/explorer/ExampleList.svelte.test.ts]
    test: "Each test finds the ID link in a new tab while the branch reads story/S-nnnn, and no link on main; close-out passed at 108104748"
    by: agent-S-1054
    at: 2026-12-30T15:47:05Z
  - criterion: "`routes/merge/[id]/+page.svelte` links the story in \"No rebase merge of S-nnnn is open\". The heading's story stays text, as table F says."
    commit: 25a44e2f8c1fe9642413f317c3f8a03aefff55c1
    files: ["flaiover/src/routes/merge/[id]/+page.svelte", flaiover/src/routes/merge/merge.svelte.test.ts]
    test: "merge.svelte.test.ts finds the link in 'No rebase merge of S-0042 is open', none in the heading; close-out passed at 108104748"
    by: agent-S-1054
    at: 2026-12-30T15:47:05Z
  - criterion: Each changed component's test finds a link for the story it names.
    commit: 25a44e2f8c1fe9642413f317c3f8a03aefff55c1
    files: [flaiover/src/lib/components/HostAgentNotice.svelte.test.ts, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, flaiover/src/lib/components/HostCleanup.svelte.test.ts, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/components/ImportPrompt.svelte.test.ts, flaiover/src/routes/design/design.svelte.test.ts, flaiover/src/lib/components/design/ProposalCompare.svelte.test.ts, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/components/explorer/SourcePicker.svelte.test.ts, flaiover/src/lib/components/explorer/ExampleList.svelte.test.ts, flaiover/src/routes/merge/merge.svelte.test.ts]
    test: "Each of the 11 changed components' tests finds its id-link; verifier review at 3c81f9a05 and its fix 108104748; close-out passed at 108104748"
    by: agent-S-1054
    at: 2026-12-30T15:47:05Z
---
# S-1054 The ops, host, design, settings, editor, and merge pages link every story ID they name

## Goal

The operator's ops, host, design, settings, and editor pages link every story ID they show. The design page drops its own `itemHref` for S-1048's module.

This is table D of E-0044's inventory, with the places the explorer found beside it.

## Acceptance criteria

- [x] `HostAgentNotice.svelte` links the story an agent was started, failed, or ended for.
- [x] `routes/ops/deployments/+page.svelte` links the story whose deploy the limit refused, the story whose kluster job holds the lock, each story in the limit line's holding and kept-from-review lists, and the story of each kluster job it names.
- [x] `HostCleanup.svelte` links the story of a cache folder up for removal, and of each one its report lists. `SettingsPanel.svelte` links the story whose shared-path claim was checked. `ImportPrompt.svelte` links the story an import's formula made, still in its code style. A cache folder's story links in the project the folder belongs to. It stays text when the story is gone or the project's key is not known. The import's story links in the new project once that project has connected, and is text until then.
- [x] `routes/design/+page.svelte` links the story whose design system is read and uses the module in place of its `itemHref`. `design/ProposalCompare.svelte` links the proposal's story.
- [x] `DocEditor.svelte`, `explorer/SourcePicker.svelte`, and `explorer/ExampleList.svelte` link the story ID inside the branch name `story/S-nnnn`, and the rest of the name stays text.
- [x] `routes/merge/[id]/+page.svelte` links the story in "No rebase merge of S-nnnn is open". The heading's story stays text, as table F says.
- [x] Each changed component's test finds a link for the story it names.

## Tasks
- T-4475 Host agent notices, the deployments page, host cleanup, and the settings panel link the story they name
- T-4476 The design page, the proposal compare, and the import prompt link their story, and the design page drops its itemHref
- T-4478 The branch name story/S-nnnn links its story in the editor and the explorer, and the merge page links its story

## Notes

The epic's proposed story 5, split in two: this story covers table D, and the charts page, table E, is a story of its own. `ExampleList.svelte` and the deployments page's holding and kept lists are the explorer's finds outside the inventory.

`routes/ops/deployments/+page.svelte` is also changed by S-1050 for its checks and deploy notices, and `HostAgentNotice.svelte` by S-1049 for its reasons. Each story changes other lines.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `HostAgentNotice.svelte`, `routes/ops/deployments/+page.svelte`, `HostCleanup.svelte`, `SettingsPanel.svelte`, and their tests | Declared. Criteria 1, 2, 3, and 7: table D's rows and the explorer's finds on the deployments page. |
| `design/components/flaiover/src/lib/components/HostCleanup.examples.json` | Layout, added on 2026-12-30. Criterion 3: the panel reads `/api/settings` too, and the examples give a project's name where flai gives its root folder. |
| `routes/design/+page.svelte`, `design/ProposalCompare.svelte`, `ImportPrompt.svelte`, and their tests | Declared. Criteria 3, 4, and 7: table D's rows, and the design page's `itemHref`, which the epic's outcome 1 retires. |
| `DocEditor.svelte`, `explorer/SourcePicker.svelte`, `explorer/ExampleList.svelte`, and their tests | Declared. Criteria 5 and 7: table D's row and the explorer's find of `ExampleList.svelte`. |
| `routes/merge/[id]/+page.svelte` and `routes/merge/merge.svelte.test.ts` | Declared. Criteria 6 and 7: table D's row. |

Not taken from co-change: `lib/settings.ts` (22%), since the settings data does not change; `docs/users/flaiover.md` (13%) and `design/system/flaiover-dashboard.md` (11%), since S-1048 describes the rule; `lib/server/repo.ts` (12%) and the flai files (`flai/cmd/serve_actions.go`, `flai/internal/hostapi/`), since no flai behaviour or host method changes. No other examples file, since no component's props change. No folder touch.

Revisited by planner-S-1054 on 2026-12-30, against main at `e9b9bc2f0`. Every line the criteria name is still plain text there. The branches of S-1014, S-1067, S-1073, and S-1078 change none of these files. Two places name a story of another project, where a link to this project's item page would open the wrong story:

- `HostCleanup.svelte`: flai lists the cache folders of every project it serves, and gives each folder's `project` as that project's root folder, not its key. A folder's story may also be `gone`, with no item to link.
- `ImportPrompt.svelte`: the story is in the project the import made, which nothing serves until it connects.

Criterion 3 and the three tasks say how, as approved on TH-1736. So do the three branch links of T-4478 that open in a new tab.

Why the limit refused a deploy is S-1050's, and flai's refusals in `SettingsPanel`, `DocEditor`, and `ExampleList` are S-1084's.

Tasks and layers: T-4475, then T-4476, then T-4478, one per layer. They share no path, but all three change flaiover, whose vitest and svelte-check tiers run over the whole project, so a sibling's half-done edit would fail the other's tests (D-0732). Chained on the orchestrator's note on TH-1601.

`after`: S-1048. This story reads its `IdLink.svelte` and the `idHref` of its `lib/idlinks.ts`, neither of which is on main yet (T-4456, T-4458).

Figures:

- Forecast 1h, `flai forecast`'s own figure (124 s per unit over size 29, before the examples file), raised from 45m. Most components draw an ID they already hold, but the two that name another project's story each need that project found and its absence tested. Four done flaiover-only stories of like size took 31m to 58m of agent time: S-1066 31m, S-1022 46m, S-1032 52m, S-1020 58m.
- Delivery 2026-12-30T13:14Z, `flai forecast`'s for 1h. flai moves it with the pull order.
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where the orchestrator's recommendation of `time_lost_per_cycle: 1h` on E-0044 awaits the operator. The value is written once it is set.
- 2026-12-30T10:12:09Z: moved to in-progress: rebase and resolve job S-1054-20261230T100438Z: story/S-1054's close-out after its clean rebase onto main stopped at flaiover with 1 finding; its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1054.log; its agent fixes it, closes out again, and moves it to review
- 2026-12-30T15:50:23Z: moved to validate: approved by orchestrator at 2026-12-30T10:00:18Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 25a44e2f8c1fe9642413f317c3f8a03aefff55c1
- Lane: S-1054-20261230T155024Z
- Enqueued verified: a235714a0d8f342de350a1c27c2ca82e86dad412
- At: 2026-12-30T15:51:48Z

Verdict: pass, all 7 criteria met, verified at a235714a0d8f342de350a1c27c2ca82e86dad412

- 1: flaiover/src/lib/components/HostAgentNotice.svelte, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts
- 2: flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts
- 3: flaiover/src/lib/components/HostCleanup.svelte, flaiover/src/lib/components/HostCleanup.svelte.test.ts, design/components/flaiover/src/lib/components/HostCleanup.examples.json, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/components/ImportPrompt.svelte, flaiover/src/lib/components/ImportPrompt.svelte.test.ts
- 4: flaiover/src/routes/design/+page.svelte, flaiover/src/routes/design/design.svelte.test.ts, flaiover/src/lib/components/design/ProposalCompare.svelte, flaiover/src/lib/components/design/ProposalCompare.svelte.test.ts
- 5: flaiover/src/lib/components/DocEditor.svelte, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/components/explorer/SourcePicker.svelte, flaiover/src/lib/components/explorer/SourcePicker.svelte.test.ts, flaiover/src/lib/components/explorer/ExampleList.svelte, flaiover/src/lib/components/explorer/ExampleList.svelte.test.ts
- 6: flaiover/src/routes/merge/[id]/+page.svelte, flaiover/src/routes/merge/merge.svelte.test.ts
- 7: flaiover/src/lib/components/HostAgentNotice.svelte.test.ts, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, flaiover/src/lib/components/HostCleanup.svelte.test.ts, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/components/ImportPrompt.svelte.test.ts, flaiover/src/routes/design/design.svelte.test.ts, flaiover/src/lib/components/design/ProposalCompare.svelte.test.ts, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/components/explorer/SourcePicker.svelte.test.ts, flaiover/src/lib/components/explorer/ExampleList.svelte.test.ts, flaiover/src/routes/merge/merge.svelte.test.ts
