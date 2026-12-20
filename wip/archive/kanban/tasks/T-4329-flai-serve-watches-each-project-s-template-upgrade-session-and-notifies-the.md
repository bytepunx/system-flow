---
id: T-4329
type: task
nature: feature
title: flai serve watches each project's template upgrade session and notifies the dashboard as it changes
status: done
parent: S-1019
owner: alex
created: 2026-12-19T19:43:32Z
updated: 2026-12-20T03:39:10Z
transitions:
  - to: ready
    at: 2026-12-20T03:16:00Z
    by: agent-S-1019
  - to: in-progress
    at: 2026-12-20T03:16:00Z
    by: agent-S-1019
  - to: done
    at: 2026-12-20T03:39:10Z
    by: agent-S-1019
stream: S-1019
tags: [cli, dashboard]
touches: [flai/internal/serve/upgradewatch.go, flai/internal/serve/upgradewatch_test.go, flai/internal/serve/serve.go, flai/internal/upgrade/finish.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/server/events-socket.ts, flaiover/src/lib/server/events-socket.test.ts, design/system/flaiover-dashboard.md]
after: [T-4328]
usage:
  source: log
  seconds: 1390
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 92
      output: 30949
      cache_read: 7828129
      cache_write: 267694
      cost: 3.7795
---
# T-4329 flai serve watches each project's template upgrade session and notifies the dashboard as it changes

## Work

T-4328 answered every upgrade method in hostapi from `flai/internal/upgrade` and running `flai upgrade`, with no `Host` interface, so nothing is left for flai serve to implement but the notifications. In `flai/internal/serve/upgradewatch.go`, as `assistantwatch.go` watches the assistant's turns, watch each served project's session state under `.flai-cache/upgrade/` and its worktree, and notify the dashboard when a file is written, a status changes, a block is resolved, or the session starts, finishes, or is abandoned. Start the watch in `serve.go` where the assistant's watch starts. If the dashboard's hub drops a notification method it does not know, make it pass this one on to the page as it passes `assistant`. It waits for T-4328, whose methods the page reads again on each notification.

## Done when

Each change to a session notifies the dashboard with the project and what changed, under tests.

## Notes
