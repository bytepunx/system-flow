---
id: T-4533
type: task
nature: improvement
title: The CLI design and the user guides describe the evidence on a tick, where it is kept, and the move's new refusal
status: backlog
parent: S-1064
owner: alex
created: 2026-12-24T17:21:45Z
updated: 2026-12-24T17:21:45Z
transitions: []
stream: S-1064
tags: [cli]
touches: [design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md]
after: [T-4530, T-4531, T-4532]
---
# T-4533 The CLI design and the user guides describe the evidence on a tick, where it is kept, and the move's new refusal

## Work

Criterion 6. It waits for T-4530, T-4531, and T-4532, so that it describes what they built.

- `design/system/flai-cli.md`: the evidence a tick takes, the front-matter block, and the move to review's refusal of stale evidence.
- `docs/users/flai.md`: `flai criteria tick`'s new flags and `flai criteria list`'s output.
- `docs/users/flai-reference.md`: regenerate it with `make flai-reference`, since it follows the command's help.

## Done when

- The documents describe the behaviour in the present tense, with no forward reference to unstarted stories.
- `flai check --strict` and the markdown lint pass. `TestReferenceIsCurrent` passes.

## Notes

Drafted by planner-E-0045.
