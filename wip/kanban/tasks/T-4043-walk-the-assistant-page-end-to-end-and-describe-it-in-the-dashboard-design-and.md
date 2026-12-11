---
id: T-4043
type: task
nature: feature
title: Walk the Assistant page end to end and describe it in the dashboard design and the user guide
status: backlog
parent: S-0955
owner: alex
created: 2026-12-11T19:16:53Z
updated: 2026-12-11T19:16:53Z
transitions: []
stream: S-0955
tags: [dashboard]
touches: [flaiover/e2e/assistant.e2e.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4042]
---
# T-4043 Walk the Assistant page end to end and describe it in the dashboard design and the user guide

## Work

Write `flaiover/e2e/assistant.e2e.ts` against a fake flai: start a conversation, see the tile pulse while the turn runs and turn unread when the reply ends, open it to clear the mark, and delete it. Give the page its paragraph in `design/system/flaiover-dashboard.md` and a section of its own in `docs/users/flaiover.md`. Waits for T-4042, whose page it walks and describes.

## Done when

The end-to-end test passes, the `design-routes` and markdown tiers pass under `flai test` on the documents, and the story's last criterion is met.

## Notes
