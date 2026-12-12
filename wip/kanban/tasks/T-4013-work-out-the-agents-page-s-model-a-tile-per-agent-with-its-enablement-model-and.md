---
id: T-4013
type: task
nature: feature
title: "Work out the Agents page's model: a tile per agent with its enablement, model, and harness, and the manifest keys each change sets"
status: done
parent: S-0949
owner: alex
created: 2026-12-11T19:14:18Z
updated: 2026-12-12T22:26:44Z
transitions:
  - to: ready
    at: 2026-12-12T22:14:09Z
    by: agent-S-0949
  - to: in-progress
    at: 2026-12-12T22:14:12Z
    by: agent-S-0949
  - to: done
    at: 2026-12-12T22:26:44Z
    by: agent-S-0949
stream: S-0949
tags: [dashboard]
touches: [flaiover/src/lib/agents.ts, flaiover/src/lib/agents.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/settings.test.ts]
usage:
  source: log
  seconds: 752
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 118
      output: 640
      cache_read: 7731169
      cache_write: 215483
      cost: 3.1866
---
# T-4013 Work out the Agents page's model: a tile per agent with its enablement, model, and harness, and the manifest keys each change sets

## Work

Write `flaiover/src/lib/agents.ts`: from `settings.get`'s agents and harnesses, a tile per agent of the project (the story's agent, the explorer, the verifier, the planner, the orchestrator, the analyzer, the curator, and each defined role), each with enabled, model, and harness name or the project's default, its page's address where it has one, and the `flai manifest set` keys an enablement, a harness, a model, or options change writes for it, with the harness list marking a disabled one. Add what `settings.ts` needs to send them. First layer: the panel builds on it.

## Done when

`agents.test.ts` covers every agent's tile and keys, the default's fallthrough, and a disabled harness, and the flaiover tiers pass under `flai test` on the files.

## Notes
