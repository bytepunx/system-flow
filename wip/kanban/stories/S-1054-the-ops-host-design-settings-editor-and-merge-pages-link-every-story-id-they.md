---
id: S-1054
type: story
nature: improvement
title: The ops, host, design, settings, editor, and merge pages link every story ID they name
status: backlog
parent: E-0044
owner: alex
created: 2026-12-23T05:53:21Z
updated: 2026-12-29T23:43:13Z
transitions: []
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/components/HostAgentNotice.svelte, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, flaiover/src/lib/components/HostCleanup.svelte, flaiover/src/lib/components/HostCleanup.svelte.test.ts, flaiover/src/routes/design/+page.svelte, flaiover/src/routes/design/design.svelte.test.ts, flaiover/src/lib/components/design/ProposalCompare.svelte, flaiover/src/lib/components/design/ProposalCompare.svelte.test.ts, flaiover/src/lib/components/ImportPrompt.svelte, flaiover/src/lib/components/ImportPrompt.svelte.test.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/components/DocEditor.svelte, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/components/explorer/SourcePicker.svelte, flaiover/src/lib/components/explorer/SourcePicker.svelte.test.ts, flaiover/src/lib/components/explorer/ExampleList.svelte, flaiover/src/lib/components/explorer/ExampleList.svelte.test.ts, "flaiover/src/routes/merge/[id]/+page.svelte", flaiover/src/routes/merge/merge.svelte.test.ts]
after: [S-1048]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 380
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 86
          output: 17143
          cache_read: 3615029
          cache_write: 90133
          cost: 1.7873
    - kind: orchestrator
      seconds: 205
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 60
          output: 502
          cache_read: 2412732
          cache_write: 173072
          cost: 0.9741
draft: true
forecast:
  duration: 45m
  delivery: 2026-12-30T12:36:00Z
  basis: "Its own forecast of 45m; 20th in the pull order with an in-progress limit of 4, behind S-1014, S-1067, S-1080, S-0241, S-1068, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1048, S-1049, S-1050, S-1051, S-1052 and S-1053."
  by: flai
  at: 2026-12-29T23:43:13Z
---
# S-1054 The ops, host, design, settings, editor, and merge pages link every story ID they name

## Goal

The operator's ops, host, design, settings, and editor pages link every story ID they show. The design page drops its own `itemHref` for S-1048's module.

This is table D of E-0044's inventory, with the places the explorer found beside it.

## Acceptance criteria

- [ ] `HostAgentNotice.svelte` links the story an agent was started, failed, or ended for.
- [ ] `routes/ops/deployments/+page.svelte` links the story whose deploy the limit refused, the story whose kluster job holds the lock, each story in the limit line's holding and kept-from-review lists, and the story of each kluster job it names.
- [ ] `HostCleanup.svelte` links the story of a cache folder up for removal, and of each one its report lists. `SettingsPanel.svelte` links the story whose shared-path claim was checked. `ImportPrompt.svelte` links the story an import's formula made, still in its code style.
- [ ] `routes/design/+page.svelte` links the story whose design system is read and uses the module in place of its `itemHref`. `design/ProposalCompare.svelte` links the proposal's story.
- [ ] `DocEditor.svelte`, `explorer/SourcePicker.svelte`, and `explorer/ExampleList.svelte` link the story ID inside the branch name `story/S-nnnn`, and the rest of the name stays text.
- [ ] `routes/merge/[id]/+page.svelte` links the story in "No rebase merge of S-nnnn is open". The heading's story stays text, as table F says.
- [ ] Each changed component's test finds a link for the story it names.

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
| `HostAgentNotice.svelte`, `routes/ops/deployments/+page.svelte`, `HostCleanup.svelte`, `SettingsPanel.svelte`, and their tests | Criteria 1, 2, 3, and 7: table D's rows and the explorer's finds on the deployments page. |
| `routes/design/+page.svelte`, `design/ProposalCompare.svelte`, `ImportPrompt.svelte`, and their tests | Criteria 3, 4, and 7: table D's rows, and the design page's `itemHref`, which the epic's outcome 1 retires. |
| `DocEditor.svelte`, `explorer/SourcePicker.svelte`, `explorer/ExampleList.svelte`, and their tests | Criteria 5 and 7: table D's row and the explorer's find of `ExampleList.svelte`. |
| `routes/merge/[id]/+page.svelte` and `routes/merge/merge.svelte.test.ts` | Criteria 6 and 7: table D's row. The explorer confirmed the test's path. |

Not taken from co-change: `lib/settings.ts` (21%), since the settings data does not change; `docs/users/flaiover.md` (13%) and `design/system/flaiover-dashboard.md` (11%), since S-1048 describes the rule; the flai files (`flai/cmd/serve_actions.go`, `flai/internal/hostapi/`), since no flai behaviour changes. No folder touch. No examples file, since no component's props change.

Revisited by planner-S-1054 on 2026-12-23: `flai touches suggest` lists nothing new for this story's own work. All 22 touches exist on main, and the lines the criteria name are there: the design page's `itemHref` (line 127), `story/{story}` in `DocEditor.svelte`, `SourcePicker.svelte`, and `ExampleList.svelte`, and "No rebase merge of" in the merge page.

Tasks and layers: T-4475, then T-4476, then T-4478, one per layer. They share no path, but all three change flaiover, whose vitest and svelte-check tiers run over the whole project, so a sibling's half-done edit would fail the other's tests (D-0732). Chained on the orchestrator's note on TH-1601.

Revisited by planner-E-0044 on 2026-12-29: every line the criteria name is still plain text on main, and `jobLine` on the deployments page and the cleanup's report joined criteria 2 and 3. Why the limit refused a deploy is S-1050's, and flai's refusals in `SettingsPanel`, `DocEditor`, and `ExampleList` are S-1084's.

`after`: S-1048. This story reads its `IdLink.svelte` and `lib/idlinks.ts`, which S-1048's plan still names (T-4456, T-4458).

Figures:

- Forecast 45m, lowered from `flai forecast`'s 1h. Size 29 counts 22 touches, but each component draws an ID it already holds, a line or two beside its test. The chain adds no work, only order. Delivery is flai's, which moves it with the pull order.
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where the orchestrator's recommendation of `time_lost_per_cycle: 1h` on E-0044 awaits the operator. The value is written once it is set.
