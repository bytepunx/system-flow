---
id: T-4062
type: task
nature: feature
title: Report every conversation's newest assistant turn in agent.status, not twenty of them, so the Activity tab can page them
status: done
parent: S-0956
owner: alex
created: 2026-12-13T01:23:16Z
updated: 2026-12-13T01:30:49Z
transitions:
  - to: ready
    at: 2026-12-13T01:23:53Z
    by: agent-S-0956
  - to: in-progress
    at: 2026-12-13T01:23:53Z
    by: agent-S-0956
  - to: done
    at: 2026-12-13T01:30:49Z
    by: agent-S-0956
stream: S-0956
tags: []
touches: [flai/internal/serve/agents_state.go, flai/internal/serve/agents_state_test.go, design/system/strategic-agents.md]
usage:
  source: log
  seconds: 416
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 29
      output: 8855
      cache_read: 1948154
      cache_write: 47519
      cost: 0.8606
---
# T-4062 Report every conversation's newest assistant turn in agent.status, not twenty of them, so the Activity tab can page them

## Work

`RoleStates` keeps at most `pastRuns`, 20, ended runs of every role. The assistant's runs are its conversations' newest turns, one per conversation (`roleRuns`), so the cap would leave the Activity tab one page of them at most. Keep every ended run for the assistant alone; its count is bounded by the conversations the operator keeps. Runs in the first layer, apart from the flaiover tasks: it shares no file with them.

## Done when

A test shows the assistant's ended runs past 20 are all reported, newest first, while another role's stay capped at 20, and the Go tiers pass under `flai test` on the package.

## Notes
