---
id: T-3828
type: task
nature: improvement
title: Say in flai-cli.md and the users guide that flai board's text names each column's kind
status: backlog
parent: S-0907
owner: alex
created: 2026-12-09T05:04:54Z
updated: 2026-12-09T05:04:54Z
transitions: []
stream: S-0907
tags: [flai, docs]
touches: [design/system/flai-cli.md, docs/users/flai.md]
after: [T-3827]
---
# T-3828 Say in flai-cli.md and the users guide that flai board's text names each column's kind

## Work

Say in the `flai board` row of `design/system/flai-cli.md`'s command table, and in the `flai board` section of `docs/users/flai.md`, that the text prints each column's kind in its header beside its WIP count, in the form T-3827 prints it, such as `testing [active] (0/2)`. Write it in the present tense, with no story reference beyond the row's own. It waits for T-3827 so that the documents quote the form the code prints.

## Done when

- Both documents say the text board names each column's kind, in the form `flai board` prints.
- `flai test design/system/flai-cli.md docs/users/flai.md` passes.

## Notes
