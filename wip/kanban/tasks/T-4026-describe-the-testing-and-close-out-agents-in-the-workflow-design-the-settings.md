---
id: T-4026
type: task
nature: feature
title: Describe the testing and close-out agents in the workflow design, the settings index, and the user guide
status: cancelled
parent: S-0952
owner: alex
created: 2026-12-11T19:15:23Z
updated: 2026-12-12T07:29:39Z
transitions:
  - to: cancelled
    at: 2026-12-12T07:29:39Z
    by: alex
stream: S-0952
tags: [cli]
touches: [design/system/workflow.md, design/system/workflow-agents.md, docs/operators/settings.md, docs/users/flai.md]
after: [T-4025]
---
# T-4026 Describe the testing and close-out agents in the workflow design, the settings index, and the user guide

## Work

Describe where the workflow file names each agent and what flai runs in `design/system/workflow.md`, add an As built section to `design/system/workflow-agents.md`, index the agents' manifest keys in `docs/operators/settings.md`, and describe them for users in `docs/users/flai.md`. Waits for T-4025, whose behaviour it describes.

## Done when

The `settings-index` and markdown tiers pass under `flai test` on the documents, and the story's last criterion is met.

## Notes
- 2026-12-12T07:29:39Z: moved to cancelled: S-0952 cancelled: deferring this feature until a later time when it is clearly beneficial
