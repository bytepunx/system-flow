---
id: T-4003
type: task
nature: feature
title: Describe the harness test in the user guide, the command reference, and the named harness section of the CLI design
status: backlog
parent: S-0946
owner: alex
created: 2026-12-11T19:13:27Z
updated: 2026-12-11T19:13:27Z
transitions: []
stream: S-0946
tags: [cli]
touches: [docs/users/flai.md, docs/users/flai-reference.md, design/system/flai-cli.md]
after: [T-4001, T-4002]
---
# T-4003 Describe the harness test in the user guide, the command reference, and the named harness section of the CLI design

## Work

Describe `flai serve agent harness test` and its checks in `docs/users/flai.md`, regenerate `docs/users/flai-reference.md` with `make flai-reference`, and list the checks and `settings.harness_test` in the named harness section of `design/system/flai-cli.md`. Waits for T-4001 and T-4002, whose command and method it describes.

## Done when

The reference and markdown tiers pass under `flai test` on the changed docs, and the story's last criterion is met.

## Notes
