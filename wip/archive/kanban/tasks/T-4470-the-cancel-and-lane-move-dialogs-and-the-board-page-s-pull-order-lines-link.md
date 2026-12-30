---
id: T-4470
type: task
nature: improvement
title: The cancel and lane move dialogs and the board page's pull order lines link each item they name
status: done
parent: S-1052
owner: alex
created: 2026-12-23T05:56:05Z
updated: 2026-12-30T11:05:24Z
transitions:
  - to: ready
    at: 2026-12-30T10:56:10Z
    by: agent-S-1052
  - to: in-progress
    at: 2026-12-30T10:56:10Z
    by: agent-S-1052
  - to: done
    at: 2026-12-30T11:05:24Z
    by: agent-S-1052
stream: S-1052
tags: [dashboard]
touches: [flaiover/src/lib/components/CancelConfirm.svelte, flaiover/src/lib/components/CancelConfirm.svelte.test.ts, flaiover/src/lib/components/LaneMoveDialog.svelte, flaiover/src/lib/components/LaneMoveDialog.svelte.test.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts]
after: [T-4467, T-4469]
usage:
  source: log
  seconds: 554
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 201
      output: 21462
      cache_read: 3798375
      cache_write: 85619
      cost: 1.728
  strategic:
    - kind: orchestrator
      seconds: 9
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 3
          output: 21
          cache_read: 159169
          cache_write: 18703
          cost: 0.2243
---
# T-4470 The cancel and lane move dialogs and the board page's pull order lines link each item they name

## Work

Criteria 5, 6, and 7. It waits for T-4467, which changes the same board page and test, and for T-4469, since both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732); the story waits for S-1048's `idHref` and `IdLink`.

- `CancelConfirm.svelte`: the items taken along, those in review, the threads resolved, and the items left with a narrative, branch, or worktree. They open in a new tab, so the reason typed is kept. The item it acts on stays text, as table F says. flai's refusal of the cancellation goes through S-1049's `LogText`.
- `LaneMoveDialog.svelte`: each story in its checkbox labels, opening in a new tab so the dialog keeps its choices; a click on the link does not toggle the box. A new test file.
- `IdLink` takes no target, so both dialogs draw an `<a>` with `idHref` for a link that opens in a new tab.
- `routes/board/+page.svelte`: the `pull order:` line links each story. The pull order answer is a `DismissibleNotice`, which links its IDs once S-1049 lands, so it needs a test and no change. The page's other action notices are S-1049's too; leave them.

## Done when

- The tests find a link for an item in each list and for an ID in a refused cancellation, and the lane dialog's box keeps its state when its link is clicked.
- The tests find a link for a story in the `pull order:` line and in the pull order answer.
- The tests also find that the item the cancel dialog acts on stays text among the items left behind, and that a cancellation that takes nothing along shows no link.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.

Changed by planner-S-1052 on 2026-12-29, as approved on TH-1734: the cancel dialog's new tab, how both dialogs draw their links, the pull order answer, and the second and third items of Done when.
