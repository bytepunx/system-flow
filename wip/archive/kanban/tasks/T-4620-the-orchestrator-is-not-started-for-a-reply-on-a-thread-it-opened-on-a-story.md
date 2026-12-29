---
id: T-4620
type: task
nature: remediation
title: The orchestrator is not started for a reply on a thread it opened on a story that is done, cancelled, or archived
status: done
parent: S-1063
owner: alex
created: 2026-12-29T12:35:36Z
updated: 2026-12-29T12:44:28Z
transitions:
  - to: ready
    at: 2026-12-29T12:35:40Z
    by: agent-S-1063
  - to: in-progress
    at: 2026-12-29T12:35:40Z
    by: agent-S-1063
  - to: done
    at: 2026-12-29T12:44:28Z
    by: agent-S-1063
stream: S-1063
tags: []
touches: [flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_reasons_test.go, design/system/strategic-agents.md]
usage:
  source: log
  seconds: 528
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 55
      output: 8681
      cache_read: 1319460
      cache_write: 92969
      cost: 0.9345
---

# T-4620 The orchestrator is not started for a reply on a thread it opened on a story that is done, cancelled, or archived

## Work

## Done when

## Notes
