---
id: T-4391
type: task
nature: feature
title: The dashboard design and the dashboard user guide describe the action buttons, how each run is followed, and the host action gate
status: backlog
parent: S-1032
owner: alex
created: 2026-12-23T03:52:07Z
updated: 2026-12-23T03:52:07Z
transitions: []
stream: S-1032
tags: [docs]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4389, T-4390]
---
# T-4391 The dashboard design and the dashboard user guide describe the action buttons, how each run is followed, and the host action gate

## Work

Criterion 6. It waits for T-4389 and T-4390, whose behaviour it describes.

- `design/system/flaiover-dashboard.md`: in the actions section S-1030 adds, describe `ActionButton.svelte`, `Actions.svelte`, the `/api/actions` route, and the followers.
- `docs/users/flaiover.md`: what the operator sees on a thread, the review page, and the inbox, and what **Turn on** does.

## Done when

- Both documents say what the code does.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
