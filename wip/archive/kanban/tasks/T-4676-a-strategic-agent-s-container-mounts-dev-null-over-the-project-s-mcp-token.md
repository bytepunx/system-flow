---
id: T-4676
type: task
nature: remediation
title: A strategic agent's container mounts /dev/null over the project's MCP token
status: done
parent: S-1086
owner: alex
created: 2026-12-30T06:16:25Z
updated: 2026-12-30T06:29:23Z
transitions:
  - to: ready
    at: 2026-12-30T06:16:29Z
    by: system-flow
  - to: in-progress
    at: 2026-12-30T06:16:30Z
    by: system-flow
  - to: done
    at: 2026-12-30T06:29:23Z
    by: agent-S-1086
stream: S-1086
tags: []
touches: [flai/internal/harness/container.go, flai/internal/harness/container_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go]
after: [T-4663]
usage:
  source: log
  seconds: 773
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 132
      output: 4725
      cache_read: 635678
      cache_write: 28162
      cost: 0.4475
---
# T-4676 A strategic agent's container mounts /dev/null over the project's MCP token

## Work

A strategic agent's container mounts the main checkout, and with it `.flai-cache/mcp.token`, whose bearer the HTTP MCP server serves unbound and unjudged. ADR-0413 §7 mounts `/dev/null` read-only over it.

- `roleStart` adds the mount after the checkout's `.git/config`.
- `flai serve` makes the file, empty, at mode 0600, before the container starts when it is missing, since docker would make it the root user's.

## Done when

- The planner's, the orchestrator's, the analyzer's, the curator's, and a defined role's container start carries the mount, and a story's container does not.
- A start with no token file makes an empty one the user owns, and one with a token leaves it as it is.
- The tests of both packages pass.

## Notes
