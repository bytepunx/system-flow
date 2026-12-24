---
id: T-4527
type: task
nature: improvement
title: An ADR records evidence on a tick, the verifier's review before every move to review, and the move's refusal of stale evidence, amending ADR-0110
status: backlog
parent: S-1064
owner: alex
created: 2026-12-24T17:21:05Z
updated: 2026-12-24T17:21:05Z
transitions: []
stream: S-1064
tags: [cli, conventions]
touches: [design/adrs/README.md]
---
# T-4527 An ADR records evidence on a tick, the verifier's review before every move to review, and the move's refusal of stale evidence, amending ADR-0110

## Work

The decision under criteria 1 to 3. It waits for nothing. The code and convention tasks follow it.

- Write an ADR with `flai adr new`. It records three things: the evidence an agent gives per ticked criterion and where it is kept, the verifier's review of the diff before every move to review, and the move's refusal of evidence that no longer holds at the head. It amends ADR-0110, which started a verifier only when the review pays. Set ADR-0110's `superseded_by` only if the new ADR replaces it whole.
- Give the cost the story's Planning weighs: S-1032 and S-1033, two of the 21 stories through the lane since 2026-12-18, each cost a story of rework. A verifier run reads the diff and the criteria, not the suite.
- The ADR's own file widens this task's touches when it is committed. Its number is not known yet. `design/adrs/README.md` is the generated index.

## Done when

- The ADR is accepted through flai, and the index lists it.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0045.
