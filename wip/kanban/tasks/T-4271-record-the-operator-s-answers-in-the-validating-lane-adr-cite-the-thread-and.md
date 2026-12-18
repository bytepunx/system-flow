---
id: T-4271
type: task
nature: research
title: Record the operator's answers in the validating lane ADR, cite the thread, and accept it
status: backlog
parent: S-1008
owner: alex
created: 2026-12-17T23:51:06Z
updated: 2026-12-17T23:51:06Z
transitions: []
stream: S-1008
tags: [cli]
touches: [design/adrs/README.md]
after: [T-4270]
---
# T-4271 Record the operator's answers in the validating lane ADR, cite the thread, and accept it

## Work

This task waits for T-4270, which writes the proposed ADR and the thread whose answers this task records.

- Read the operator's answer to each choice on the thread T-4270 opened on S-1008. Ask again on that thread only what the answer leaves open.
- Write each answer into the ADR's Decision. Move each option not chosen to `## Alternatives considered`, with why it lost. Under `### Choices for the operator`, say each was decided and cite the thread by its ID and date, as ADR-0301 cites TH-1198.
- Accept the ADR with `flai adr accept`, which dates it and writes the index, `design/adrs/README.md`, again.
- Tick criteria 1 and 2 with `criteria_tick` once each is verified.

## Done when

- The ADR's status is `accepted`, and `design/adrs/README.md` lists it as accepted.
- Each of the eleven choices has a decision, and the ADR cites the thread's answer for each choice the operator decided.
- Criteria 1 and 2 of S-1008 are ticked.
- `flai check --strict` and the markdown lint pass on the ADR.

## Notes

- The ADR's file is the one T-4270 writes. `task_done` widens this task's touches to it.
