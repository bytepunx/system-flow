---
id: T-4255
type: task
nature: feature
title: The baseline story.md names today's task loop and hand-off before review
status: backlog
parent: S-1004
owner: alex
created: 2026-12-17T21:13:41Z
updated: 2026-12-17T21:13:41Z
transitions: []
stream: S-1004
tags: [cli, template]
touches: [flai/internal/roles/baseline/story.md, template/root/design/workflows/roles/story.md, design/workflows/roles/story.md]
after: [T-4254]
---
# T-4255 The baseline story.md names today's task loop and hand-off before review

## Work

Write today's steps in today's order (commit, tell, sync, move, log, touches, check, inbox, as `taskdone.Run` runs them) and today's hand-off before review into the baseline `story.md`, and keep its three copies equal. Waits for T-4254, whose validation the file must pass.

## Done when

- The copies are equal, the baseline test passes, and `flai check --strict` reports nothing on them.

## Notes
