---
id: T-4385
type: task
nature: feature
title: The dashboard design's channel section and the flai user guides say what an action is, where flai writes one, and how it is followed
status: backlog
parent: S-1031
owner: alex
created: 2026-12-23T03:50:45Z
updated: 2026-12-23T04:07:03Z
transitions: []
stream: S-1031
tags: [docs]
touches: [design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/users/flai-reference.md, docs/users/flai.md]
after: [T-4382, T-4383, T-4384]
---
# T-4385 The dashboard design's channel section and the flai user guides say what an action is, where flai writes one, and how it is followed

## Work

Criterion 6. It waits for T-4382, T-4383, and T-4384, whose behaviour it describes.

- `design/system/flaiover-dashboard.md`, `## The channel to flai on the host`: actions on `threads.list` entries, and the read and event that follow a run.
- `docs/users/flai-reference.md` (`### flai hostapi`) and `docs/users/flai.md` (threads): what an action is, that the send-back carries **Rebase and resolve**, and that a story's agent still reads its commands.

## Done when

- The three documents say what the code does.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
