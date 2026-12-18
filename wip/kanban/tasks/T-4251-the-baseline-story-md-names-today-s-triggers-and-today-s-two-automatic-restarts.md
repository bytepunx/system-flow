---
id: T-4251
type: task
nature: feature
title: The baseline story.md names today's triggers and today's two automatic restarts
status: backlog
parent: S-1003
owner: alex
created: 2026-12-17T21:13:25Z
updated: 2026-12-17T21:13:25Z
transitions: []
stream: S-1003
tags: [cli, template]
touches: [flai/internal/roles/baseline/story.md, template/root/design/workflows/roles/story.md, design/workflows/roles/story.md]
after: [T-4250]
---
# T-4251 The baseline story.md names today's triggers and today's two automatic restarts

## Work

Write today's triggers and `auto_restarts: 2`, the value of `config.DefaultAutoRestarts`, into the baseline `story.md`, and keep its three copies equal. Waits for T-4250, whose validation the file must pass.

## Done when

- The copies are equal, the baseline test passes, and `flai check --strict` reports nothing on them.

## Notes
