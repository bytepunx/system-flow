---
id: T-4470
type: task
nature: improvement
title: The cancel and lane move dialogs and the board page's pull order lines link each item they name
status: backlog
parent: S-1052
owner: alex
created: 2026-12-23T05:56:05Z
updated: 2026-12-29T22:01:20Z
transitions: []
stream: S-1052
tags: [dashboard]
touches: [flaiover/src/lib/components/CancelConfirm.svelte, flaiover/src/lib/components/CancelConfirm.svelte.test.ts, flaiover/src/lib/components/LaneMoveDialog.svelte, flaiover/src/lib/components/LaneMoveDialog.svelte.test.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts]
after: [T-4467, T-4469]
---
# T-4470 The cancel and lane move dialogs and the board page's pull order lines link each item they name

## Work

Criteria 5, 6, and 7. It waits for T-4467, which changes the same board page and test, and for T-4469, since both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732); the story waits for S-1048's `IdLink`.

- `CancelConfirm.svelte`: the items taken along, those in review, the threads resolved, and the items left with a narrative, branch, or worktree. The item it acts on stays text, as table F says. flai's refusal of the cancellation goes through S-1049's `LogText`.
- `LaneMoveDialog.svelte`: each story in its checkbox labels, opening in a new tab so the dialog keeps its choices; a click on the link does not toggle the box. A new test file.
- `routes/board/+page.svelte`: the pull order answer and the `pull order:` line link each story. The page's action notices are `DismissibleNotice`'s, which S-1049 changes; leave them.

## Done when

- The tests find a link for an item in each list and for an ID in a refused cancellation, and the lane dialog's box keeps its state when its link is clicked.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.
