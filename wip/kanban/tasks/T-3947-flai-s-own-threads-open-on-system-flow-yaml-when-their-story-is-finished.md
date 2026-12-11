---
id: T-3947
type: task
nature: remediation
title: flai's own threads open on system-flow.yaml when their story is finished
status: done
parent: S-0929
owner: alex
created: 2026-12-11T01:06:36Z
updated: 2026-12-11T01:43:50Z
transitions:
  - to: ready
    at: 2026-12-11T01:43:49Z
    by: agent-S-0929
  - to: in-progress
    at: 2026-12-11T01:43:49Z
    by: agent-S-0929
  - to: done
    at: 2026-12-11T01:43:50Z
    by: agent-S-0929
stream: S-0929
tags: [flai]
touches: [flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/jobwait.go, flai/internal/serve/forge.go, flai/internal/serve/forgestatus.go, flai/internal/serve/agents_restart.go, flai/internal/sendback/sendback.go, flai/internal/mergequeue/bisect.go]
after: [T-3945]
usage:
  source: log
  seconds: 1
  estimated: true
  priced_by: estimate
  models: []
---
# T-3947 flai's own threads open on system-flow.yaml when their story is finished

## Work

Each thread flai opens on a story goes through `threads.NewByFlai`, and the kluster pass finds and resolves the one on `system-flow.yaml`.

## Done when

Tests show a teardown's failure on a cancelled story and a send back on a finished one open on `system-flow.yaml`, once.

## Notes

Waits for the threads package's functions.
