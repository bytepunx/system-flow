---
id: T-4020
type: task
nature: research
title: Set out the designs for a testing agent and a close-out agent, how a workflow file names each, and recommend one with its stories
status: done
parent: S-0951
owner: alex
created: 2026-12-11T19:14:57Z
updated: 2026-12-11T20:03:30Z
transitions:
  - to: ready
    at: 2026-12-11T20:00:55Z
    by: agent-S-0951
  - to: in-progress
    at: 2026-12-11T20:00:56Z
    by: agent-S-0951
  - to: done
    at: 2026-12-11T20:03:30Z
    by: agent-S-0951
stream: S-0951
tags: [cli]
touches: [design/system/workflow-agents.md]
after: [T-4019]
usage:
  source: log
  seconds: 154
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 15
      output: 5896
      cache_read: 1820933
      cache_write: 102121
      cost: 1.2991
---
# T-4020 Set out the designs for a testing agent and a close-out agent, how a workflow file names each, and recommend one with its stories

## Work

In `design/system/workflow-agents.md`, set out at least two designs for each agent: what it is given, what it may change, what it answers, and when it runs (on a failed close-out, on entry to a state, as a sub-agent role beside `explore` and `verify`, or otherwise); how a workflow file names it in a state's `runs` or a transition, what `flai check` validates, and how its harness, model, and `enabled` are set on the Agents settings page; check the proposed names against those `flai/internal/roles` reserves; compare the designs on cost, risk, and fit; and recommend one with the stories that would build it. Then open a thread on the story asking the operator to decide, the recommendation first. Waits for T-4019, whose Today section the designs build on.

## Done when

The document meets the story's second, third, and fourth criteria, the markdown tier passes under `flai test` on it, and the thread is open.

## Notes
