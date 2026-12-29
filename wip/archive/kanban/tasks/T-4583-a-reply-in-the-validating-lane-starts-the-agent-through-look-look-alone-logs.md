---
id: T-4583
type: task
nature: feature
title: A reply in the validating lane starts the agent through look, look alone logs the agent being off, and a held reply survives the move from review into the lane
status: done
parent: S-1061
owner: alex
created: 2026-12-28T23:37:16Z
updated: 2026-12-29T00:16:59Z
transitions:
  - to: ready
    at: 2026-12-28T23:37:24Z
    by: agent-S-1061
  - to: in-progress
    at: 2026-12-28T23:37:24Z
    by: agent-S-1061
  - to: done
    at: 2026-12-29T00:16:59Z
    by: agent-S-1061
stream: S-1061
tags: []
touches: [flai/internal/serve/thread_sendback.go, flai/internal/serve/thread_sendback_test.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/agents_restart.go, flai/internal/threads/threads.go]
usage:
  source: log
  seconds: 2375
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 212
      output: 17540
      cache_read: 4312056
      cache_write: 193407
      cost: 2.3366
---
# T-4583 A reply in the validating lane starts the agent through look, look alone logs the agent being off, and a held reply survives the move from review into the lane

## Work

## Done when

## Notes
