---
id: T-4175
type: task
nature: remediation
title: The design says how an assistant turn's agent notification and event are named, and I-0472 is closed
status: done
parent: S-0991
owner: alex
created: 2026-12-17T08:31:57Z
updated: 2026-12-17T09:57:19Z
transitions:
  - to: ready
    at: 2026-12-17T09:56:48Z
    by: agent-S-0991
  - to: in-progress
    at: 2026-12-17T09:56:49Z
    by: agent-S-0991
  - to: done
    at: 2026-12-17T09:57:19Z
    by: agent-S-0991
stream: S-0991
tags: [docs]
touches: [design/system/strategic-agents.md, design/system/flaiover-dashboard.md, design/issues/I-0472-the-assistant-s-page-does-not-read-its-runs-again-when-a-turn-starts-or-ends.md]
after: [T-4173, T-4174]
usage:
  source: log
  seconds: 30
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 11
      output: 1615
      cache_read: 1161310
      cache_write: 24439
      cost: 0.4368
---
# T-4175 The design says how an assistant turn's agent notification and event are named, and I-0472 is closed

## Work

Write down what T-4173 and T-4174 built, in the sections that say how the other roles' runs are named:

- `design/system/strategic-agents.md`, § The assistant (S-0953) › How a turn runs, its step "The record", or § From the dashboard: when a turn starts, cannot start, or ends, `flai serve` tells the dashboard with an `agent` notification that carries the project and `role: assist`, and logs an `agent` event with `id` and `title` `assistant`, `type` `role`, and `fields.role` `assist`. Say it as § The curator's run and how it ended says it for the curator.
- `design/system/flaiover-dashboard.md`, the role pages' paragraph that begins "Each page reads its route again": the hub names an assistant turn, whose notification carries `role: assist`, as `assistant` (`ASSISTANT` in `$lib/server/agent.ts`), and the assistant's page reads again on it.

Then close the issue with `flai issue close I-0472 --reason`, saying that flai serve names an assistant turn `role: assist` in its `agent` notification and `assistant` in its `agent` event, and that the dashboard's hub maps it to `assistant`, which the assistant's page follows.

It waits for T-4173 and T-4174: it describes what they built, and the issue closes only once both are done.

## Done when

- Both design sections name the assistant turn's notification and event as the code now sends them.
- `flai issue show I-0472` reads closed, with the reason.
- `flai test` passes on the two design files, with the markdown lint and `design-routes`.

## Notes
