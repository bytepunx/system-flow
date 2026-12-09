---
id: T-3851
type: task
nature: improvement
title: Describe how a story closes an issue the main checkout held uncommitted
status: backlog
parent: S-0911
owner: alex
created: 2026-12-09T05:06:38Z
updated: 2026-12-09T05:06:38Z
transitions: []
stream: S-0911
tags: [docs, issues]
touches: [design/system/continuous-improvement.md, docs/users/flai.md]
after: [T-3846, T-3849]
---
# T-3851 Describe how a story closes an issue the main checkout held uncommitted

## Work

Describe the behaviour T-3846 and T-3849 built, whichever of them T-3844's ADR kept; it waits for both because it describes what they change, and either may be cancelled. In `design/system/continuous-improvement.md` § Cadence, in the list item on recording from a story, say what happens to an issue the main checkout holds uncommitted when its story starts or closes it, linking the ADR. In `docs/users/flai.md` § From an analyzer's issue to a story and the `issue_close` row of the MCP tools table, say the same for the user. Write each in its own sentence or list item, in the present tense, with no forward reference.

## Done when

- Both documents describe the behaviour as built and link the ADR.
- The markdown lint passes on both files.

## Notes
