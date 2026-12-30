---
id: T-4658
type: task
nature: remediation
title: A send-back thread the agent asked the operator on blocks the story as awaiting them, and only flai's newest entry leaves it out
status: done
parent: S-1067
owner: alex
created: 2026-12-30T02:35:35Z
updated: 2026-12-30T02:39:51Z
transitions:
  - to: ready
    at: 2026-12-30T02:35:38Z
    by: agent-S-1067
  - to: in-progress
    at: 2026-12-30T02:35:39Z
    by: agent-S-1067
  - to: done
    at: 2026-12-30T02:39:51Z
    by: agent-S-1067
stream: S-1067
tags: []
touches: [flai/internal/serve/agents_launch.go, flai/internal/serve/agents_test.go, flai/internal/sendback/sendback.go, design/system/workflow.md, design/system/flai-cli.md, docs/users/flai.md]
usage:
  source: log
  seconds: 252
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 45
      output: 6552
      cache_read: 1382221
      cache_write: 57711
      cost: 0.7148
---

# T-4658 A send-back thread the agent asked the operator on blocks the story as awaiting them, and only flai's newest entry leaves it out

## Work

## Done when

## Notes
