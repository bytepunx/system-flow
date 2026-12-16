---
id: T-4142
type: task
nature: improvement
title: Say what the principle means for a user and for a contributor in docs/users/index.md and docs/contributors/index.md
status: backlog
parent: S-0977
owner: alex
created: 2026-12-16T16:05:29Z
updated: 2026-12-16T16:05:29Z
transitions: []
stream: S-0977
tags: [docs]
touches: [docs/users/index.md, docs/contributors/index.md]
after: [T-4137]
---
# T-4142 Say what the principle means for a user and for a contributor in docs/users/index.md and docs/contributors/index.md

## Work

Waits for T-4137: both guides link the ADR it writes.

For criterion 4, in a few sentences each, for its own reader:

- `docs/users/index.md`: what a user can expect of flaiover. What they do is meant to be done from the dashboard; a step that sends them to a shell is a gap the project records and works to remove, or one a documented reason keeps there. Point to the list in `docs/operators/index.md` and to how to report one.
- `docs/contributors/index.md`: what a contributor's change is held to. A new feature can be used from the dashboard, or its design says why not; a shell step met while working is filed as an issue. Put it where the guide says how a story is worked, or under a heading of its own near it.

Link the ADR from both. Bump `updated` in both.

## Done when

- Each guide says it in a few sentences for its reader and links the ADR.
- `flai check --strict` and the markdown lint pass on both.

## Notes
