---
id: T-4267
type: task
nature: feature
title: A runbook says how to change each part of the story's agent, and the design and guides link it
status: backlog
parent: S-1007
owner: alex
created: 2026-12-17T21:14:49Z
updated: 2027-01-02T09:13:16Z
transitions: []
stream: S-1007
tags: [cli, template]
touches: [docs/operators/runbooks/change-the-story-agent.md, docs/operators/runbooks/README.md, docs/operators/index.md, design/system/strategic-agents.md, design/system/workflow-agents.md, docs/users/flai.md]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 8
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 2
          output: 20
          cache_read: 72442
          cache_write: 26103
          cost: 0.1245
---
# T-4267 A runbook says how to change each part of the story's agent, and the design and guides link it

## Work

Write `docs/operators/runbooks/change-the-story-agent.md` on the model of `change-the-board.md`: one section each for what the agent is told and its additions, its sub-agents, what it may do, when it starts, its task loop, and a second story role, and how such a change is accepted and upgraded. List it in the runbooks README and in `docs/operators/index.md`'s Runbooks row. Write the overview in `design/system/strategic-agents.md` § Role files, `design/system/workflow-agents.md` § Today, and `docs/users/flai.md` § Who works a story: its agent, linking the runbook. Waits for no task: it shares no path with the test.

## Done when

- The runbook covers each part, the indexes list it, and the markdown lint and `flai check --strict` pass.

## Notes

Added by planner-S-1007 on 2026-12-29, from the documents at `ba366f8ac` and the plans of S-0998 to S-1006. Write each point as the stories built it, reading S-0997's ADR first.

- **What the runbook must tell beside the six parts:**
  - when a change takes effect: once it is on main, so a story that changes the loop closes its own tasks by the old one;
  - what flai does with a file that does not parse, and how the operator gets out of it, as `change-the-board.md` § If main's file cannot be run does for the board;
  - that `flai role definition --write` is run again after a sub-agent's file changes, for sessions started by hand;
  - what no file loosens, the guard's floor;
  - who may set which role works a story (TH-1721), and how the restart limit's levels are ordered (S-1003).
- **What the agent is told:** say that a rule every agent keeps is in a convention and is changed there, and name no rule that S-1006 may move.
- **Sentences in § Role files that the story role may make untrue,** which its siblings may leave: that a project which wants a built-in role told or started otherwise for good defines a role of its own; that upgrade merges every baseline role file at the marker; and that the template ships six role files.
- **In `workflow-agents.md` § Today,** `Its definition` says the story's agent has no role file. S-0998 changes it. Check that nothing there still says so, and that the explorer and the verifier are described as role files.
- Planner (planner-E-0040, 2027-01-02): say in the runbook that the operator alone accepts a change of the manifest's mapping (S-1005), and that no agreement of the delegate's lifts that, for the mapping or for the role files (S-1000).
