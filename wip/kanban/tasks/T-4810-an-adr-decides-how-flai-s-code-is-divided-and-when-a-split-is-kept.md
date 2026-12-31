---
id: T-4810
type: task
nature: research
title: An ADR decides how flai's code is divided and when a split is kept
status: backlog
parent: S-1117
owner: agent
created: 2026-12-31T12:59:10Z
updated: 2026-12-31T12:59:54Z
transitions: []
stream: S-1117
tags: [cli]
touches: [design/adrs/README.md, design/system/code-domains.md]
after: [T-4809]
---
# T-4810 An ADR decides how flai's code is divided and when a split is kept

## Work

Criterion 6. Its place in the plan: after the seams are proposed, since the figures there are its context.

Write the ADR with `flai adr new`: domains inside one Go module and one binary; which way imports may go; what a thin entry point is and what may stay in one; that a new boundary names the test covering it; and that a split is kept only if it moves its target measure, with what happens when it does not. Give the alternatives the epic names: separate services, separate modules, and splitting by file size.

It refines ADR-0411 only where test selection is said to follow the domains later. Leave that selection to the story that builds it. Ask the operator on a thread on this story only for a choice the epic does not settle.

## Done when

- The ADR is accepted, in the index, and linked from `code-domains.md`.
- `flai check --strict` and the markdown lint pass.

## Notes
