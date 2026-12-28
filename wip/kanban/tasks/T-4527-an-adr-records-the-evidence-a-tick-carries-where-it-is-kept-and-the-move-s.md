---
id: T-4527
type: task
nature: improvement
title: An ADR records the evidence a tick carries, where it is kept, and the move's refusal of evidence that no longer holds, refining ADR-0379
status: done
parent: S-1064
owner: alex
created: 2026-12-24T17:21:05Z
updated: 2026-12-28T20:08:37Z
transitions:
  - to: ready
    at: 2026-12-28T20:08:03Z
    by: system-flow
  - to: in-progress
    at: 2026-12-28T20:08:04Z
    by: system-flow
  - to: done
    at: 2026-12-28T20:08:37Z
    by: agent-S-1064
stream: S-1064
tags: [cli, conventions]
touches: [design/adrs/README.md]
usage:
  source: log
  seconds: 33
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 20
      output: 2304
      cache_read: 408088
      cache_write: 18304
      cost: 0.2301
    - model: claude-sonnet-5-6
      input: 18
      output: 9475
      cache_read: 841000
      cache_write: 174406
      cost: 0.6149
---
# T-4527 An ADR records the evidence a tick carries, where it is kept, and the move's refusal of evidence that no longer holds, refining ADR-0379

## Work

The decision under criteria 1 and 3. It waits for nothing. The code and convention tasks follow it.

- Write an ADR with `flai adr new`. It records the evidence an agent gives for each criterion it ticks, where it is kept, and the move to review's refusal of evidence that no longer holds at the head. It refines ADR-0379, whose items 1 and 2 say that ticking is unchanged.
- Key an entry on the criterion's words, as a waiver is (ADR-0379 item 3). Rewording or unticking the criterion ends it.
- Say what a sync does. It rebases the branch and gives its commits new names, so evidence recorded before it no longer holds. After the close-out the agent checks each criterion against the diff at the head and records its evidence again, in one call. ADR-0379's number and hash rules stay.
- Say who is the operator, as `flai criteria waive` judges it, and that the operator's tick has no evidence.
- Say what a formula's instance gives: its step's task, as the orchestrator's acceptance takes (ADR-0271).
- The verifier's review before every move to review is S-1069's decision, in an ADR of its own.
- The ADR's own file widens this task's touches when it is committed. Its number is not known yet. `design/adrs/README.md` is the generated index.

## Done when

- The ADR is accepted through flai, and the index lists it.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0045. Reworded by planner-S-1064 for the split approved on TH-1666.
