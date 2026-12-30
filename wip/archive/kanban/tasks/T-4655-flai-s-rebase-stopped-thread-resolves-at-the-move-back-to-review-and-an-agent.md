---
id: T-4655
type: task
nature: feature
title: flai's Rebase stopped thread resolves at the move back to review, and an agent sent back on the operator's own thread leaves it to them
status: done
parent: S-1067
owner: alex
created: 2026-12-30T00:44:54Z
updated: 2026-12-30T01:08:56Z
transitions:
  - to: ready
    at: 2026-12-30T00:57:03Z
    by: agent-S-1067
  - to: in-progress
    at: 2026-12-30T00:57:03Z
    by: agent-S-1067
  - to: done
    at: 2026-12-30T01:08:56Z
    by: agent-S-1067
stream: S-1067
tags: []
touches: [flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go]
usage:
  source: log
  seconds: 713
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 30
      output: 4450
      cache_read: 938663
      cache_write: 39191
      cost: 0.4854
---

# T-4655 flai's Rebase stopped thread resolves at the move back to review, and an agent sent back on the operator's own thread leaves it to them

## Work

## Done when

## Notes
