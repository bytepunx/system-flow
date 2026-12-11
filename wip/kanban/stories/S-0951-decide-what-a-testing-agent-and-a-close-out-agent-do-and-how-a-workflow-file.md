---
id: S-0951
type: story
nature: research
title: Decide what a testing agent and a close-out agent do and how a workflow file plugs each into a state or a transition
status: in-progress
parent: E-0038
owner: alex
created: 2026-12-11T19:10:17Z
updated: 2026-12-11T19:56:38Z
transitions:
  - to: ready
    at: 2026-12-11T19:22:34Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-11T19:56:38Z
    by: agent-S-0951
tags: [cli]
topics: [agents, workflow]
touches: [design/system/workflow-agents.md, design/system/README.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 28
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 7
          output: 52
          cache_read: 382671
          cache_write: 25877
          cost: 0.1424
cost_of_delay:
  value: 36
  by: planner-E-0038
  at: 2026-12-11T19:21:31Z
forecast:
  duration: 45m
  delivery: 2026-12-12T03:50:00Z
  basis: "flai forecast gave 15m from 4 done research stories (128 s per unit, size 7); raised to 45m because a findings document comparing designs, as design/system/agent-coordination.md is, runs far past 7 units of size, and the basis is thin."
  by: planner-E-0038
  at: 2026-12-11T19:18:27Z
finalized:
  by: orchestrator
  at: 2026-12-11T19:21:59Z
---
# S-0951 Decide what a testing agent and a close-out agent do and how a workflow file plugs each into a state or a transition

## Goal

A story's agent writes the code, runs the tests, and closes the story out, all on one harness and model, and the close-out itself is a script `flai serve` runs as a job with no model (ADR-0229). The operator wants agents of their own for testing and for close-out work, so that a cheaper or a stronger model, or another harness, can take each, and wants them pluggable into the workflow file (`design/workflows/board.md`, ADR-0301), whose states' `runs` and transitions' `verify` name only suites and kluster steps today. Find out what each agent should do, where in the story's life each would run, and how the workflow file names one, and recommend a design the operator can decide on.

## Acceptance criteria

- [ ] `design/system/workflow-agents.md` says what the story's agent, the close-out job, the verifier, and the workflow file's `runs` and `verify` do today, with the code and ADRs each rests on.
- [ ] It sets out at least two designs for a testing agent and a close-out agent: what each is given, what it may change, what it answers, and when it runs, such as on a failed close-out, on entry to a state, or as a sub-agent role beside `explore` and `verify`.
- [ ] It sets out how a workflow file would name an agent in a state's `runs` or a transition, what flai checks of that, and how such an agent's harness, model, and enablement are chosen on the Agents settings page.
- [ ] It names the agents' names, checking them against the names `flai/internal/roles` reserves, and recommends one design with the stories that would build it.
- [ ] The operator's decision is recorded at the end of the document once given on the story's thread.

## Tasks
- T-4019 Write what the story's agent, the close-out job, the verifier, and the workflow file's runs and verify do today
- T-4020 Set out the designs for a testing agent and a close-out agent, how a workflow file names each, and recommend one with its stories
- T-4021 Record the operator's decision on the workflow agents at the end of the document

## Notes

A research story is accepted without a release (ADR-0025). The story that builds the agents is drafted from this one's decision.

### Planning

Touches, and where each came from:

- `design/system/workflow-agents.md`: the criteria name it; a new findings document, as `design/system/agent-coordination.md` and `design/system/agent-context.md` are (T-4019, T-4020, T-4021).
- `design/system/README.md`: layout; the index of `design/system` lists each document (T-4019).
- Left out: what `flai touches suggest` lists for these seeds (`design/adrs/README.md`, `design/README.md`, `design/system/project-manifest.md`), since research writes no ADR and changes no other design document.

The story names no `after`: the research reads what is on main today.

Figures:

- Forecast 45m, delivery 2026-12-12T03:50:00Z: `flai forecast` gave 15m, 128 s per unit of size over 4 done research stories on claude-opus-5-5 in the medium band, times size 7. Raised to 45m: a findings document that compares designs, as `design/system/agent-coordination.md` does, takes far more than 7 units of size, and four stories are a thin basis. The delivery moves by the same 30 minutes.
- Cost of delay 36.00 USD a week: `flai cod` on the 45m forecast, its share of E-0038's 500 USD a week penalty over the epic's open stories' forecasts. Kept as computed.
