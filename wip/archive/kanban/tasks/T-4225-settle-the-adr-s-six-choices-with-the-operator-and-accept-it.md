---
id: T-4225
type: task
nature: feature
title: Settle the ADR's six choices with the operator and accept it
status: done
parent: S-0997
owner: alex
created: 2026-12-17T21:07:28Z
updated: 2027-01-02T11:58:12Z
transitions:
  - to: ready
    at: 2027-01-02T11:51:19Z
    by: agent-S-0997
  - to: in-progress
    at: 2027-01-02T11:51:20Z
    by: agent-S-0997
  - to: done
    at: 2027-01-02T11:58:11Z
    by: agent-S-0997
stream: S-0997
tags: [conventions]
touches: [design/adrs/README.md, design/adrs/0440-the-story-s-agent-the-explorer-and-the-verifier-are-built-in-role-files-in-adr.md]
after: [T-4224]
usage:
  source: log
  seconds: 125
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 24
      output: 12122
      cache_read: 1913425
      cache_write: 57570
      cost: 0.9984
    - model: claude-sonnet-5-6
      input: 7
      output: 3924
      cache_read: 206057
      cache_write: 41947
      cost: 0.1647
---
# T-4225 Settle the ADR's six choices with the operator and accept it

## Work

Open one thread on S-0997 with the ADR's six choices, the recommendation first for each, and end the session until it is answered. Write the answers into the ADR's Decision, move the alternatives the operator declined to Alternatives considered, and accept it with `flai adr accept`. Waits for T-4224, whose proposed ADR it puts to the operator.

## Done when

- Every choice has the operator's answer, or a recommendation the operator confirmed, on the thread.
- The ADR is accepted and records each answer.
- `flai check --strict` passes.

## Notes

- Planner (planner-S-0997, 2026-12-29): ask in the same thread about the points T-4224's Notes list that change what an agent may do: a file that does not parse, the copy that is read, and TH-1721's question if it is still open.
- S-1067's branch holds ADR-0410, under which a move to review is refused while a thread on the story is open. Once it lands, this thread must be resolved before the story goes to review.
- Planner (planner-E-0040, 2027-01-02): while the `delegate` host action is on, the delegate may answer the thread in the operator's place, and its decision counts as the operator's answer (ADR-0433 §5). Cite it in the ADR as the delegate's. An overrule by the operator replaces it.
