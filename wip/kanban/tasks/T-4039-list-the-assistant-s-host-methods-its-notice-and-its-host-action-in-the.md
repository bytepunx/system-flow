---
id: T-4039
type: task
nature: feature
title: List the assistant's host methods, its notice, and its host action in the dashboard design and the settings index
status: backlog
parent: S-0954
owner: alex
created: 2026-12-11T19:16:31Z
updated: 2026-12-11T19:16:31Z
transitions: []
stream: S-0954
tags: [cli]
touches: [design/system/flaiover-dashboard.md, docs/operators/settings.md]
after: [T-4038]
---
# T-4039 List the assistant's host methods, its notice, and its host action in the dashboard design and the settings index

## Work

List `assistant.list`, `get`, `send`, `read`, and `delete` and the turn notice in the host API section of `design/system/flaiover-dashboard.md`, and the `assistant` host action and what it allows in `docs/operators/settings.md`. Waits for T-4038, whose methods it lists.

## Done when

The `settings-index` and markdown tiers pass under `flai test` on the two documents, and the story's last criterion is met.

## Notes
