---
id: T-4032
type: task
nature: feature
title: Describe the assistant in the strategic agents design, the user guide, the command reference, and the settings index
status: backlog
parent: S-0953
owner: alex
created: 2026-12-11T19:15:59Z
updated: 2026-12-11T19:16:08Z
transitions: []
stream: S-0953
tags: [cli]
touches: [design/system/strategic-agents.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-4035]
---
# T-4032 Describe the assistant in the strategic agents design, the user guide, the command reference, and the settings index

## Work

Give the assistant a section of its own in `design/system/strategic-agents.md`: its role file, its conversations and where they are kept, its turns, its permissions, and its host action. Describe `flai assistant` in `docs/users/flai.md`, regenerate `docs/users/flai-reference.md`, and index `assistant.agent` and the `assistant` host action in `docs/operators/settings.md`. Waits for T-4035, whose commands it describes, and through it for T-4031.

## Done when

The reference, `settings-index`, and markdown tiers pass under `flai test` on the documents, and the story's last criterion is met.

## Notes
