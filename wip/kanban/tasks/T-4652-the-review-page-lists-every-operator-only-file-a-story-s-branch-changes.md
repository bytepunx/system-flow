---
id: T-4652
type: task
nature: feature
title: The review page lists every operator-only file a story's branch changes
status: backlog
parent: S-1000
owner: alex
created: 2026-12-29T22:36:22Z
updated: 2026-12-29T22:36:22Z
transitions: []
stream: S-1000
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4236]
---
# T-4652 The review page lists every operator-only file a story's branch changes

## Work

Show, in the review page's box for a story only the operator accepts (`accept-protected` in `flaiover/src/lib/components/Review.svelte`), each operator-only file the branch changes. Today `operatorOnlyPaths` lists the preview's one `workflow_file`, then `protected`, so a branch that changes `story.md` and `explore.md` would show the sentence over an incomplete list. Read the files from the fields T-4236 gives the acceptance preview. Say so in `design/system/flaiover-dashboard.md`, in the `/review/:id` and `GET /api/items/:id/acceptance` rows, and in `docs/users/flaiover.md` under what blocks acceptance. Waits for T-4236, whose preview fields it reads.

## Done when

- `Review.svelte.test.ts` covers a branch that changes one role file, one that changes two, and one that changes the board's file, a role file, and a protected path, with each file listed once.
- A preview from a flai that gives `workflow_file` alone still lists that file, and a branch that changes none of the files shows no box.
- Both documents describe what the box lists.

## Notes

- Planning (planner-S-1000, 2026-12-29): if T-4236 needs no new preview field, this task changes only the tests and the words.
