---
id: T-4456
type: task
nature: improvement
title: idlinks.ts finds each artifact ID in a text and gives it its href
status: backlog
parent: S-1048
owner: alex
created: 2026-12-23T05:54:47Z
updated: 2026-12-23T05:54:47Z
transitions: []
stream: S-1048
tags: [dashboard]
touches: [flaiover/src/lib/idlinks.ts, flaiover/src/lib/idlinks.test.ts]
---
# T-4456 idlinks.ts finds each artifact ID in a text and gives it its href

## Work

Criteria 1 and 6, the unit half. It waits for nothing: the other tasks build on this module.

- One pattern for the kinds `E-`, `S-`, `T-`, `TH-`, `MS-`, `ADR-`, `I-`, and `D-`, three or more digits, as a whole word.
- `idHref(id)`: the item page for an epic, story, or task through `resolve('/items/[id]')`, `/threads?thread=<id>` for a thread, `/messages#<id>` for a conversation, and `/go/<id>` for an ADR, an issue, or a digest entry.
- `splitIds(text)`: plain runs and ID runs, in order. It runs after the log path split, so an ID inside a log path or a repository path stays part of that path, as `reasonParts` does with `splitLogPaths`.

## Done when

- Unit tests cover each kind's href, an ID at the start and end of a text, an ID inside a log path, a three-digit fixture ID, and look-alikes such as `MS-DOS` and `S-` with no digits.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.
