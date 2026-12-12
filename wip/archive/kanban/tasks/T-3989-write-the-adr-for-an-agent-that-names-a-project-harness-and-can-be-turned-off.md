---
id: T-3989
type: task
nature: feature
title: Write the ADR for an agent that names a project harness and can be turned off
status: done
parent: S-0944
owner: alex
created: 2026-12-11T19:12:07Z
updated: 2026-12-12T19:12:16Z
transitions:
  - to: ready
    at: 2026-12-12T19:11:21Z
    by: agent-S-0944
  - to: in-progress
    at: 2026-12-12T19:11:21Z
    by: agent-S-0944
  - to: done
    at: 2026-12-12T19:12:16Z
    by: agent-S-0944
stream: S-0944
tags: [cli]
touches: [design/adrs/README.md, design/adrs/0372-an-agent-names-a-project-harness-by-its-name-an-adapter-type-still-resolving.md]
usage:
  source: log
  seconds: 55
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 116
      output: 4900
      cache_read: 1006033
      cache_write: 50340
      cost: 0.587
---
# T-3989 Write the ADR for an agent that names a project harness and can be turned off

## Work

Write an ADR with `flai adr new` that decides: an agent's `harness` in `system-flow.yaml` names one of the project's harnesses; a value equal to an adapter type resolves, for a manifest written before, to the project's harness of that name; `enabled: false` on the default agent, its `explore` and `verify` roles, `planning.agent`, `orchestration.agent`, `analysis.agent`, `digest.agent`, and `roles.<name>.agent` makes flai serve start nothing for that agent and say so; a start on a disabled harness is refused; and `used_by` lists, per harness, the agents that name it, an agent with no harness counting under the harness the project's default resolves to. Cite the ADR of S-0943 and ADR-0251. The code tasks implement it.

## Done when

The ADR is written, accepted in the story's branch, and indexed, and it answers each point above.

## Notes
