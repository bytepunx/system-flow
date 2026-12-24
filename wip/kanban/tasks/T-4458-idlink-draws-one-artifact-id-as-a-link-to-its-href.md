---
id: T-4458
type: task
nature: improvement
title: IdLink draws one artifact ID as a link to its href
status: backlog
parent: S-1048
owner: alex
created: 2026-12-23T05:54:57Z
updated: 2026-12-23T05:54:57Z
transitions: []
stream: S-1048
tags: [dashboard]
touches: [flaiover/src/lib/components/IdLink.svelte, flaiover/src/lib/components/IdLink.svelte.test.ts, design/components/flaiover/src/lib/components/IdLink.examples.json]
after: [T-4456]
---
# T-4458 IdLink draws one artifact ID as a link to its href

## Work

Criterion 3. It waits for T-4456, whose `idHref` it draws.

- Props: the ID, an optional label shown in its place, and an optional class.
- The link carries the project the page is under, as `lib/projectlinks.ts` does for the links it tags.
- An examples file with one example per kind.

## Done when

- Component tests cover an item ID, a thread ID, an ADR ID, a label, and the project parameter.
- `flai test` on the changed paths passes, `components.examples` included.

## Notes

Drafted by planner-E-0044.
