---
id: T-3989
type: task
nature: feature
title: Write the ADR for an agent that names a project harness and can be turned off
status: backlog
parent: S-0944
owner: alex
created: 2026-12-11T19:12:07Z
updated: 2026-12-11T19:12:07Z
transitions: []
stream: S-0944
tags: [cli]
touches: [design/adrs/README.md]
---
# T-3989 Write the ADR for an agent that names a project harness and can be turned off

## Work

Write an ADR with `flai adr new` that decides: an agent's `harness` in `system-flow.yaml` names one of the project's harnesses; a value equal to an adapter type resolves, for a manifest written before, to the project's harness of that name; `enabled: false` on the default agent, its `explore` and `verify` roles, `planning.agent`, `orchestration.agent`, `analysis.agent`, `digest.agent`, and `roles.<name>.agent` makes flai serve start nothing for that agent and say so; a start on a disabled harness is refused; and `used_by` lists, per harness, the agents that name it, an agent with no harness counting under the harness the project's default resolves to. Cite the ADR of S-0943 and ADR-0251. The code tasks implement it.

## Done when

The ADR is written, accepted in the story's branch, and indexed, and it answers each point above.

## Notes
