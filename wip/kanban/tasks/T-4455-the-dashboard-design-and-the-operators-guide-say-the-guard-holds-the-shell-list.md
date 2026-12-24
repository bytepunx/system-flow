---
id: T-4455
type: task
nature: improvement
title: The dashboard design and the operators guide say the guard holds the shell list and the code together
status: backlog
parent: S-1047
owner: alex
created: 2026-12-23T04:03:14Z
updated: 2026-12-23T04:03:14Z
transitions: []
stream: S-1047
tags: [docs]
touches: [design/system/flaiover-dashboard.md, docs/operators/index.md]
after: [T-4453, T-4454]
---
# T-4455 The dashboard design and the operators guide say the guard holds the shell list and the code together

## Work

Criterion 5. It waits for T-4453 and T-4454, whose guard it describes.

- `design/system/flaiover-dashboard.md`, the actions section: the two tests, what each checks, and how a failure is settled.
- `docs/operators/index.md`, the introduction to [What you still do in a shell](../../../docs/operators/index.md#what-you-still-do-in-a-shell): a step added to the code with no button needs its row here, and the tests check it.

## Done when

- Both documents say what the tests do.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
