---
id: T-4660
type: task
nature: improvement
title: Write the ADR that takes the Go tests that need real git out of the close-out and leaves them to the validating lane
status: in-progress
parent: S-1085
owner: alex
created: 2026-12-30T03:09:17Z
updated: 2026-12-30T03:55:44Z
transitions:
  - to: ready
    at: 2026-12-30T03:55:43Z
    by: agent-S-1085
  - to: in-progress
    at: 2026-12-30T03:55:44Z
    by: agent-S-1085
stream: S-1085
tags: [cli]
touches: [design/adrs/README.md]
---
# T-4660 Write the ADR that takes the Go tests that need real git out of the close-out and leaves them to the validating lane

## Work

It waits for nothing: the shape is in the story's Goal and in its Notes under Planning. Write it with `flai adr new`, refining ADR-0409. It records:

- the operator's decision of 2026-12-30, that the close-out uses no integration tier for now, as a first step before a project controls its own gates;
- the figures behind it: the scoped run's times since S-1078, the whole tier's before it, and the whole suite's in the lane;
- what changes of ADR-0409: §1's suites on the two moves before the lane, and §2's scoped tier, which stays in the manifest for a run by its suite's name and in no close-out. §3, §4, and §5 stand;
- `go-test` in its place: `flai/**`, so that an embedded file counts as a change to its package, and `parallel`, beside `flaiover`;
- what it gives up: a test that needs real git, or that reads the whole monorepo, first runs in the lane, after review, and a failure there is a send-back. `integration` failed in 7 of 130 close-out runs from 15 to 29 December;
- the gate that now carries more: an acceptance by hand from the lane, refused until the lane's suites passed at the story's head;
- the alternatives: removing the scoped tier, which opens I-0505's gap again; the changed packages alone in the close-out, as D-0819 measures it; and leaving `go-test` unmarked, which saves nothing for a story that also changes `flaiover/`.

## Done when

- The ADR is accepted, refines ADR-0409, has the topics cli, flai, workflow, manifest, and testing, and is in the index.
- It states only what this story changes, and names no story still to come.
- `flai check --strict` and the markdown lint pass.

## Notes

The ADR's own file has no name yet, so the touches leave it out: `task_done` adds it.
