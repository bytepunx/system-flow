---
id: T-4258
type: task
nature: feature
title: The roles README, flai-cli.md, and the user guide say flai task done's steps come from the story role
status: backlog
parent: S-1004
owner: alex
created: 2026-12-17T21:13:54Z
updated: 2026-12-17T21:13:54Z
transitions: []
stream: S-1004
tags: [template]
touches: [design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/flai-cli.md, docs/users/flai.md, template/CHANGELOG.md]
after: [T-4256, T-4257]
---
# T-4258 The roles README, flai-cli.md, and the user guide say flai task done's steps come from the story role

## Work

Write `## The task loop` in the roles README and its template copy: the steps, which are fixed, and the hand-off before review. Say in `design/system/flai-cli.md` and `docs/users/flai.md`, where they describe `flai task done`, that its steps come from the story role. Add a line under `## Unreleased` in `template/CHANGELOG.md`. Waits for T-4256 and T-4257, whose behaviour the text describes.

## Done when

- The documents describe what the story built, and the markdown lint and `flai check --strict` pass.

## Notes
