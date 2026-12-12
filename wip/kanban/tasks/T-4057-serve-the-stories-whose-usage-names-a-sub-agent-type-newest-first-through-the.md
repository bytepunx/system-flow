---
id: T-4057
type: task
nature: feature
title: Serve the stories whose usage names a sub-agent type, newest first, through the host read usage.subagents
status: done
parent: S-0958
owner: alex
created: 2026-12-12T00:30:52Z
updated: 2026-12-12T08:21:20Z
transitions:
  - to: ready
    at: 2026-12-12T08:08:17Z
    by: agent-S-0958
  - to: in-progress
    at: 2026-12-12T08:08:18Z
    by: agent-S-0958
  - to: done
    at: 2026-12-12T08:21:20Z
    by: agent-S-0958
stream: S-0958
tags: [cli]
touches: [flai/internal/hostapi/subagents.go, flai/internal/hostapi/subagents_test.go, flai/internal/hostapi/hostapi.go, flai/internal/guard/guard_tables.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md]
after: [T-4056]
usage:
  source: log
  seconds: 780
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 55
      output: 264
      cache_read: 1701164
      cache_write: 79478
      cost: 0.7123
---
# T-4057 Serve the stories whose usage names a sub-agent type, newest first, through the host read usage.subagents

## Work

Add the host read `usage.subagents`, which takes a project and a sub-agent `type`, such as `explorer` or `verifier`, and answers the stories, archived ones included, whose `usage.subagents` names it: each with its ID, title, state, the time of its last transition, and that type's runs, calls, and cost. They come newest first, by the last transition. It waits for T-4056, whose `usage.Subagent` it reads.

A host read joins the lists D-0612 names, so these files are in its touches from the start:

- `flai/internal/hostapi/subagents.go` and its test: the method.
- `flai/internal/hostapi/hostapi.go`: its entry in the method table.
- `flai/internal/guard/guard_tables.go`: `HostAPIReads`, so every agent may run it through `flai hostapi`.
- `flai/internal/hostapi/writes_test.go` and `guardreads_test.go`: the tables that class every method.
- `flaiover/src/lib/server/agent.ts`: `REQUIRED_METHODS`, which `contract_test.go` checks against flai's table.
- `design/system/flai-cli.md`: the `flai hostapi` row that names every method.

Its tests cover a project with a story that used the explorer and the verifier, one that used neither, and an archived story.

## Done when

`usage.subagents` answers the stories that used the type, newest first, and none for a type no story used; the contract and guard tests pass; and `flai test` passes on the changed paths.

## Notes
