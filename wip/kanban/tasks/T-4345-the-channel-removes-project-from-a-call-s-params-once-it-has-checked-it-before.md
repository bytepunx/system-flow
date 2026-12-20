---
id: T-4345
type: task
nature: remediation
title: The channel removes project from a call's params once it has checked it, before the method reads them
status: done
parent: S-1023
owner: alex
created: 2026-12-20T12:15:36Z
updated: 2026-12-20T12:54:58Z
transitions:
  - to: ready
    at: 2026-12-20T12:39:48Z
    by: agent-S-1023
  - to: in-progress
    at: 2026-12-20T12:39:48Z
    by: agent-S-1023
  - to: done
    at: 2026-12-20T12:54:58Z
    by: agent-S-1023
stream: S-1023
tags: [flai, channel]
touches: [flai/internal/channel/channel.go, flai/internal/channel/channel_test.go]
usage:
  source: log
  seconds: 910
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 19
      output: 4065
      cache_read: 1229968
      cache_write: 70780
      cost: 0.7971
  strategic:
    - kind: orchestrator
      seconds: 9
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 8
          cache_read: 24931
          cache_write: 572
          cost: 0.0094
---
# T-4345 The channel removes project from a call's params once it has checked it, before the method reads them

## Work

In `flai/internal/channel/channel.go`, `Client.call` checks `project` in a call's params against the key it serves and then passes the params on unchanged. Every host method that decodes its params strictly then refuses `project`: `strictParams` in `flai/internal/hostapi/upgrade.go` for the seven `upgrade.*` methods, and `harnessTest` in `flai/internal/hostapi/settings.go` for `settings.harness_test` (I-0507).

- After the project check, decode the params as a JSON object, delete the `project` key, and pass the method the object re-encoded. Params that were absent or empty stay absent. Params that held only `project` become `{}`.
- Update the comment above `call` to say the channel removes `project` before dispatch, so a method never sees it (I-0163, I-0507).
- In `flai/internal/channel/channel_test.go`, add a test that registers a method recording the params it got and calls it with `{"project":"harbour","x":1}`. It must get `{"x":1}`. A call with `{"project":"harbour"}` alone must reach it as `{}`.

Waits for no task: it is the fix the other tasks test and describe.

## Done when

- `Client.call` dispatches a method's params without `project`.
- The new channel test passes, and `flai test flai/internal/channel/channel.go flai/internal/channel/channel_test.go` passes.

## Notes
