---
id: T-4437
type: task
nature: improvement
title: The review page's forge status draws Push to the forge and follows the pull request after it
status: backlog
parent: S-1042
owner: alex
created: 2026-12-23T04:00:39Z
updated: 2026-12-23T06:41:45Z
transitions: []
stream: S-1042
tags: [dashboard]
touches: [flaiover/src/lib/components/ForgeStatus.svelte, flaiover/src/lib/components/ForgeStatus.svelte.test.ts, design/components/flaiover/src/lib/components/ForgeStatus.examples.json, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, "flaiover/src/routes/api/items/[id]/forge/+server.ts"]
after: [T-4435, T-4480]
---
# T-4437 The review page's forge status draws Push to the forge and follows the pull request after it

## Work

Criterion 3. It waits for T-4435, whose method the button runs.

- `ForgeStatus.svelte`: where the story's branch is behind its pull request, or the pull request could not be read for want of a push, draw **Push to the forge** with S-1032's `Actions.svelte`. After the click, follow the pull request's status the component already shows.

## Done when

- Tests in `ForgeStatus.svelte.test.ts` find the button where a push is due, and none where it is not.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
