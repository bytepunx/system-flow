---
id: S-0871
type: story
nature: remediation
title: Preserve pending edits in all data forms (start with story) so that a user's edits are preserved if the page/form refreshes mid-edit before they can save
status: done
owner: alex
created: 2026-12-05T19:47:19Z
updated: 2026-12-05T20:15:01Z
transitions:
  - to: ready
    at: 2026-12-05T19:47:20Z
    by: alex
  - to: in-progress
    at: 2026-12-05T19:48:03Z
    by: agent-S-0871
  - to: review
    at: 2026-12-05T20:13:21Z
    by: agent-S-0871
  - to: done
    at: 2026-12-05T20:15:01Z
    by: orchestrator
tags: []
topics: [dashboard]
touches: [flaiover/src, flaiover/src/lib/formdraft.ts, flaiover/src/lib/formdraft.test.ts, flaiover/src/lib/components/ItemEditor.svelte, flaiover/src/lib/components/ItemEditor.svelte.test.ts, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", flaiover/src/lib/components/NewItemForm.svelte, flaiover/src/lib/components/NewItemForm.svelte.test.ts, flaiover/src/lib/components/NewAdrForm.svelte, flaiover/src/lib/components/NewAdrForm.svelte.test.ts, flaiover/src/lib/components/DocEditor.svelte, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/components/DeploySettings.svelte, flaiover/src/lib/components/DeploySettings.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1530
  priced_by: harness
  turns:
    - day: 2026-12-05
      ceremony: 3
      hand_edits: 1
      work: 68
  models:
    - model: claude-opus-5-5
      input: 368
      output: 150685
      cache_read: 25531024
      cache_write: 704948
      cost: 12.6764
  strategic:
    - kind: planner
      seconds: 1104
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 42
          output: 29958
          cache_read: 1350158
          cache_write: 101656
          cost: 0.075
        - model: claude-opus-5-5
          input: 190
          output: 24660
          cache_read: 9314393
          cache_write: 134772
          cost: 3.435
    - kind: orchestrator
      seconds: 168
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 36
          output: 352
          cache_read: 1174400
          cache_write: 204832
          cost: 0.4516
        - model: claude-sonnet-5-5
          input: 6
          output: 47
          cache_read: 45027
          cache_write: 39947
          cost: 0.0704
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: alex
    at: 2026-12-05T20:05:32Z
  value: 37.5
  by: planner-S-0871
  at: 2026-12-05T20:05:50Z
forecast:
  duration: 2h30m
  delivery: 2026-12-05T22:20:00Z
  basis: "Six tasks in three layers, about 25m each: a shared draft module, four form components with tests, and two docs; flai's 6m sized the story by its one criterion and one touch."
  by: planner-S-0871
  at: 2026-12-05T19:52:21Z
---
# S-0871 Preserve pending edits in all data forms (start with story) so that a user's edits are preserved if the page/form refreshes mid-edit before they can save

## Goal

When attempting to edit a story, something causes the form to re-fresh and any pending changes to any field are lost as it re-populates (including an empty value) the entire form. An operator should never lose edits due to an update from the server or refresh event in the browser.

## Acceptance criteria
- [x] When an operator is making changes to one or more form fields, those changes persist despite data arriving from the server or the page refreshing.

## Tasks
- T-3711 A form's pending edits are kept per browser and laid over a fresh read when the form opens again
- T-3712 The story and epic editor keeps what the operator typed through a reload of its data or of the page
- T-3713 The new story and new ADR forms keep what the operator typed through a remount and a reload of the page
- T-3714 The document editor keeps unsaved changes per document through a remount and a reload of the page
- T-3715 The deploy settings form rebases its fields on a read of the settings and keeps unsaved edits through a reload of the page
- T-3716 The design and the user guide say which forms keep pending edits and how

## Notes

### Planning

Cause, from reading the code (not run in a browser): the item page draws only the sidebar pane shown (`PageSidebar.svelte` around line 175), so leaving the Story pane unmounts `ItemEditor.svelte` while the page's `editing` flag stays true. Coming back mounts it again, and its `load()` refills every field from `/api/items/<id>/edit`, from empty `$state` first. The live reload (`follow(['item'])`) does not write into the form. A reload of the page keeps nothing, since no form but the design tokens keeps a draft (`$lib/design/draft.ts`).

Touches:

- `flaiover/src`: declared by the operator, kept as a folder touch. The story's title asks for all data forms, and the agent may find more forms to change under it than the tasks name (`design/ProposeChange.svelte`, `QuestionAnswer.svelte`, `SettingsPanel.svelte` were not traced). flai replaces it in the claim with the tasks' files once they name them (ADR-0096).
- `flaiover/src/lib/formdraft.ts` and its test: design, the draft module T-3711 adds after the pattern of `$lib/design/draft.ts`.
- `ItemEditor.svelte`, `routes/items/[id]/+page.svelte`, and their tests: layout, the editor and the page that mounts it.
- `NewItemForm.svelte`, `NewAdrForm.svelte`, `DocEditor.svelte`, `DeploySettings.svelte`, and their tests: layout, the other forms that hold typed input in `$state` only or refill it whole from a read.
- `design/system/flaiover-dashboard.md` § Forms read again (S-0574) and `docs/users/flaiover.md` § Editing a story or an epic: design, where the rule for forms read again and the editor are described.
- `flai touches suggest` listed co-changes from the folder touch only (flai CLI and host API files); none applies, since the change is in the browser alone.

Forecast: 2h30m, delivered about 22:20Z from the start at 19:49Z. `flai forecast` gave 6m, sizing the story at 2 from one criterion and one touch; six tasks of about 25m each over three layers stand behind 2h30m.

Cost of delay: 37.50 USD a week, as `flai cod` works it out from the operator's input on TH-1357, `time_lost_per_cycle: 15m` at 150 USD an hour, one cycle a week. Kept as given: a lost edit costs the operator retyping time, with no revenue or penalty.

No `after`: the story reads nothing another open story writes.

### Verification

Criterion 1 is verified by component tests in jsdom, in the close-out at 75d6bdb. They cover each form keeping a typed edit across an unmount and remount with the draft in `localStorage`, which is what a page reload restores from, and a new read of the data laid over the form without losing the edit. Each test file says which form it covers: `ItemEditor`, the item page, `NewItemForm`, `NewAdrForm`, `DocEditor`, `EditorDialog`, and `DeploySettings`. It was not tried in a live browser.

### Accepted by the orchestrator

- Verified: 75d6bdbe3e9fb4aac9b3549921bfe99e96359da2
- At: 2026-12-05T20:15:01Z

Verdict: Criterion 1 is met for all seven forms, every changed file is under the story's touches, and the close-out passed at 75d6bdb.
- 1: flaiover/src/lib/formdraft.ts, flaiover/src/lib/formdraft.test.ts, flaiover/src/lib/components/ItemEditor.svelte, flaiover/src/lib/components/ItemEditor.svelte.test.ts, flaiover/src/routes/items/[id]/+page.svelte, flaiover/src/routes/items/[id]/item.svelte.test.ts, flaiover/src/lib/components/NewItemForm.svelte, flaiover/src/lib/components/NewItemForm.svelte.test.ts, flaiover/src/lib/components/NewAdrForm.svelte, flaiover/src/lib/components/NewAdrForm.svelte.test.ts, flaiover/src/lib/components/DocEditor.svelte, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/edit.ts, flaiover/src/lib/components/EditorDialog.svelte, flaiover/src/lib/components/EditorDialog.svelte.test.ts, flaiover/src/lib/editor.svelte.ts, flaiover/src/routes/edit/[...path]/+page.svelte, flaiover/src/lib/components/DeploySettings.svelte, flaiover/src/lib/components/DeploySettings.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md
