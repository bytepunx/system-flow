---
id: T-4660
type: task
nature: improvement
title: Write the ADR that limits the close-out's Go tests to the short ones of the changed packages, on two cores, and leaves the rest to the validating lane
status: done
parent: S-1085
owner: alex
created: 2026-12-30T03:09:17Z
updated: 2026-12-30T04:56:46Z
transitions:
  - to: ready
    at: 2026-12-30T03:55:43Z
    by: agent-S-1085
  - to: in-progress
    at: 2026-12-30T03:55:44Z
    by: agent-S-1085
  - to: done
    at: 2026-12-30T04:56:46Z
    by: agent-S-1085
stream: S-1085
tags: [cli]
touches: [design/adrs/README.md, design/workflows/board.md, flai/internal/verify/story_test.go]
usage:
  source: log
  seconds: 3662
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 554
      output: 24511
      cache_read: 3704216
      cache_write: 183827
      cost: 2.7
---
# T-4660 Write the ADR that limits the close-out's Go tests to the short ones of the changed packages, on two cores, and leaves the rest to the validating lane

## Work

It waits for nothing. Write it with `flai adr new`, refining ADR-0409. It records:

- the operator's decisions of 2026-12-30: no integration tier in the close-out, `-short` for the changed packages alone, and two cores, as a first step before a project controls its own gates;
- the figures behind it: the scoped run's times since S-1078, the whole tier's before it, the whole suite's in the lane, and the measured runs of `go-test` at two cores;
- what changes of ADR-0409: §1's suites on the two moves before the lane, and §2's scoped tier, which stays in the manifest for a run by its suite's name and in no close-out. §3, §4, and §5 stand;
- what it sets aside: S-0722's one core for a close-out's Go tests, and the importers S-0547 gave `go-test` for I-0221;
- `go-test` in its place: `flai/**`, so that an embedded file counts as a change to its package, and `parallel`, beside `flaiover`;
- what it gives up: a test of an importing package, one that needs real git, and one that reads the whole monorepo first fail in the lane, after review, and a failure there is a send-back;
- the gate that now carries more: an acceptance by hand from the lane, refused until the lane's suites passed at the story's head;
- the alternatives: the changed packages and their importers on one core; removing the scoped tier, which opens I-0505's gap again; and leaving `go-test` unmarked, which saves nothing for a story that also changes `flaiover/`.

## Done when

- The ADR is accepted, refines ADR-0409, has the topics cli, flai, workflow, manifest, and testing, and is in the index.
- It states only what this story changes, and names no story still to come.
- `flai check --strict` and the markdown lint pass.

## Notes

The ADR's own file has no name yet, so the touches leave it out: `task_done` adds it.

Revised by agent-S-1085 on 2026-12-30 to the operator's second and third decisions (TH-1744).
