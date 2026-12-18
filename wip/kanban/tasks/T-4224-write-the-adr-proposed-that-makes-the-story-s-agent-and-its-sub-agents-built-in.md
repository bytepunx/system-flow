---
id: T-4224
type: task
nature: feature
title: Write the ADR, proposed, that makes the story's agent and its sub-agents built-in role files
status: backlog
parent: S-0997
owner: alex
created: 2026-12-17T21:07:23Z
updated: 2026-12-17T21:07:23Z
transitions: []
stream: S-0997
tags: [conventions]
touches: [design/adrs/README.md]
---
# T-4224 Write the ADR, proposed, that makes the story's agent and its sub-agents built-in role files

## Work

Write the ADR with `flai adr new`, status proposed. It refines ADR-0207, ADR-0236, ADR-0250, and ADR-0060. It covers the story role file's fields, situations, and template fields; the sub-agent role files and their generated definitions; the grant, trigger, and task loop vocabularies and the guard's floor; how a story role is chosen; how upgrade and acceptance treat the files; and the baseline. Read `flai/internal/harness/harness.go` (`Prompt`, its `why` switch, and `Request`) for the situations and fields, and `flai/internal/roles/start.go` for how a strategic role's `start` is rendered today. Write each of the six choices in E-0040's Notes under `Choices for the operator`, with the recommendation first. Waits for no task.

## Done when

- The ADR is in `design/adrs/`, status proposed, with every section the story's criteria 1 to 5 and 7 name.
- `flai check --strict` passes.

## Notes
