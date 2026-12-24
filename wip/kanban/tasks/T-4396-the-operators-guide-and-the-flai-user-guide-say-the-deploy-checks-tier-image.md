---
id: T-4396
type: task
nature: improvement
title: The operators guide and the flai user guide say the deploy, checks, tier, image, and upgrade threads carry buttons
status: backlog
parent: S-1033
owner: alex
created: 2026-12-23T03:53:07Z
updated: 2026-12-23T20:55:17Z
transitions: []
stream: S-1033
tags: [docs]
touches: [design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md]
after: [T-4393, T-4394, T-4395, T-4482]
---
# T-4396 The operators guide and the flai user guide say the deploy, checks, tier, image, and upgrade threads carry buttons

## Work

Criterion 6. It waits for T-4393, T-4394, and T-4395, whose threads it describes.

- Where `docs/operators/index.md` and `docs/users/flai.md` tell the operator to run `flai kluster deploy`, `flai kluster up`, `flai test <tier>`, `flai image ensure`, or `flai host upgrade --version` after one of these threads, say the thread's button does it. Keep the command where a document is for a shell user or a story's agent.

## Done when

- The two documents say what the threads now carry.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
