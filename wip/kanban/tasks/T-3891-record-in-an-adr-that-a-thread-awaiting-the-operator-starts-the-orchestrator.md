---
id: T-3891
type: task
nature: improvement
title: Record in an ADR that a thread awaiting the operator starts the orchestrator only when its newest entry is by a story's agent or a planner, and say so in the design
status: done
parent: S-0915
owner: alex
created: 2026-12-09T05:08:12Z
updated: 2026-12-09T05:39:31Z
transitions:
  - to: ready
    at: 2026-12-09T05:37:31Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T05:37:31Z
    by: system-flow
  - to: done
    at: 2026-12-09T05:39:31Z
    by: agent-S-0915
stream: S-0915
tags: [flai]
touches: [design/adrs/README.md, design/system/strategic-agents.md, design/system/workflow.md, design/adrs/0350-the-condition-awaits-orchestrator-holds-for-a-thread-that-awaits-the-operator.md]
usage:
  source: log
  seconds: 120
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 34
      output: 8297
      cache_read: 1884124
      cache_write: 94110
      cost: 1.1597
---
# T-3891 Record in an ADR that a thread awaiting the operator starts the orchestrator only when its newest entry is by a story's agent or a planner, and say so in the design

## Work

Propose the remedy for I-0445 from its instance, as the story's goal asks, and record it before it is built.

- Write an ADR with `flai adr new`, refining ADR-0211 (the `awaits-orchestrator` condition) and ADR-0285 §6 (who answers the starved board's thread). Decision: `{event: thread, when: awaits-orchestrator}` holds for a thread that awaits the orchestrator, as now, and for one that awaits the operator only when its newest entry is by a story's agent (`agent-S-nnnn`) or a planner (`planner-…`), the threads the orchestrator may answer under `answer_threads` and `plan_backlog_stories`. A thread whose newest entry is `flai serve`'s, such as each entry on the starved board's thread (ADR-0285, ADR-0321), or any other writer's, still awaits the operator in the inbox, on the dashboard, and in ADR-0205's reminder, but starts no orchestrator run. Give I-0445's figures as its context: eleven starts between 2026-12-02 and 2026-12-07, 23 activity entries naming TH-1353 or TH-1361, each with no action. List the alternatives: `inbox.Summarize` not marking a `flai serve` entry as awaiting the operator (rejected: ADR-0285 §6 wants the thread in the operator's inbox and reminders), and filtering by the starved thread's title alone (rejected: every `flai serve` thread has the same exposure). Accept it with `flai adr accept`, which regenerates `design/adrs/README.md`.
- In `design/system/strategic-agents.md` § The orchestrator › Starting and stopping it, rewrite the trigger table's `awaits-orchestrator` row to say which threads awaiting the operator start the run, with the new ADR's link, and make the `ready-empty` row's note about the starved thread say the thread starts no run.
- In `design/system/workflow.md` § Cadence, add to the paragraph that says the orchestrator leaves the starved board's thread alone that its entries start no orchestrator run, with the ADR's link.

Waits for nothing: the decision comes first, and the code and the user docs build on it.

## Done when

- The ADR is accepted and listed in `design/adrs/README.md`.
- The two design sections say which threads awaiting the operator start the orchestrator, and link the ADR.
- `flai check --strict` and the markdown lint pass on the changed files.

## Notes
