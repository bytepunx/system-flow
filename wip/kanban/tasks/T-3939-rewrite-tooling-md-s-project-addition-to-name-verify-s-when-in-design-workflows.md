---
id: T-3939
type: task
nature: improvement
title: Rewrite tooling.md's project addition to name verify's when in design/workflows/board.md and ADR-0359
status: backlog
parent: S-0927
owner: alex
created: 2026-12-10T20:37:43Z
updated: 2026-12-10T20:37:43Z
transitions: []
stream: S-0927
tags: [flai]
touches: [design/conventions/tooling.md]
---
# T-3939 Rewrite tooling.md's project addition to name verify's when in design/workflows/board.md and ADR-0359

## Work

It waits for no task of this story. It changes only the words that describe the files the first task changes, so the two can run together.

- In `design/conventions/tooling.md`, below the marker only, rewrite the project addition's clause "they keep `queue` and `when`, ADR-0323". Name `verify`'s `when` in `design/workflows/board.md` and ADR-0359 in its place.
- Leave the rest of the project addition and the whole baseline as they are.

## Done when

- The project addition names `verify`'s `when` in `design/workflows/board.md` and links ADR-0359, and no longer says the tiers keep `queue` and `when`.
- Nothing above the marker changed.
- The markdown lint passes on `design/conventions/tooling.md`.

## Notes
