---
id: T-4637
type: task
nature: improvement
title: The review page's lane, job, blocker, and queue text link the IDs they name
status: backlog
parent: S-1082
owner: agent
created: 2026-12-29T22:00:05Z
updated: 2026-12-29T22:00:05Z
transitions: []
stream: S-1082
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts]
---
# T-4637 The review page's lane, job, blocker, and queue text link the IDs they name

## Work

Criteria 1, 2, 6, and 7 for these texts. It waits for nothing in this story; the story waits for S-1048's `IdLink` and S-1049's `LogText`.

- Draw each of these with `LogText` in `Review.svelte`: the lane section, the Rebase and resolve box, the blockers, the approval waits, the pull request's blockers, the waiting lines of the verify and the kluster, the send-back, and the merge queue's refusal.
- A joined list, such as what a rebase clears, is one `LogText` over the joined words.
- Leave the page's own sentences about its story as they are.

## Done when

- The page's test finds a link for a story in a blocker, in a lane hold, in `Waits on`, in a send-back's reason, and in a queue refusal, for a `TH-` ID in one of them, and none where the text names no ID.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.
