---
id: T-4520
type: task
nature: improvement
title: The CLI design and the user guide describe the answered-thread list and the resolve at the move to review
status: backlog
parent: S-1062
owner: alex
created: 2026-12-24T17:19:08Z
updated: 2026-12-24T17:19:08Z
transitions: []
stream: S-1062
tags: [cli]
touches: [design/system/flai-cli.md, docs/users/flai.md]
after: [T-4518, T-4519]
---
# T-4520 The CLI design and the user guide describe the answered-thread list and the resolve at the move to review

## Work

Criterion 6. It waits for T-4518 and T-4519, so that it describes what they built.

- `design/system/flai-cli.md`: the list in `task_done` and `inbox`, and the resolve at the move to review, with what it leaves alone.
- `docs/users/flai.md`: `flai task done`'s new lines, and that `flai move` to review resolves the answered threads.

## Done when

- Both documents describe the behaviour in the present tense, with no forward reference to unstarted stories.
- `flai check --strict` and the markdown lint pass on them.

## Notes

Drafted by planner-E-0045.
