---
id: T-4466
type: task
nature: improvement
title: The documents page links the artifact IDs in a document's front matter values
status: backlog
parent: S-1051
owner: alex
created: 2026-12-23T05:55:46Z
updated: 2026-12-23T05:55:46Z
transitions: []
stream: S-1051
tags: [dashboard]
touches: ["flaiover/src/routes/docs/[...path]/+page.svelte", flaiover/src/routes/docs/docs.svelte.test.ts]
---
# T-4466 The documents page links the artifact IDs in a document's front matter values

## Work

Criteria 3 and 4, the front matter half. It waits for nothing in this story; the story waits for S-1048's module and `IdLink`.

- Each front matter value is drawn with its IDs linked in place of `String(v)`; a list value is drawn entry by entry, joined as today. A value with no ID reads as it does now.

## Done when

- The docs page test finds a linked `supersedes` entry on an ADR and a linked story on an issue, and a value with no ID unchanged.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.
