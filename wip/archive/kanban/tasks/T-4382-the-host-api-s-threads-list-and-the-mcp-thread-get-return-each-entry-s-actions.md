---
id: T-4382
type: task
nature: feature
title: The host API's threads.list and the MCP thread_get return each entry's actions
status: done
parent: S-1031
owner: alex
created: 2026-12-23T03:50:24Z
updated: 2026-12-24T05:41:48Z
transitions:
  - to: ready
    at: 2026-12-24T05:14:48Z
    by: agent-S-1031
  - to: in-progress
    at: 2026-12-24T05:14:50Z
    by: agent-S-1031
  - to: done
    at: 2026-12-24T05:41:48Z
    by: agent-S-1031
stream: S-1031
tags: [cli]
touches: [flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/cmd/thread.go, flai/cmd/thread_test.go]
after: [T-4381]
usage:
  source: log
  seconds: 1618
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 497
      output: 14299
      cache_read: 3554796
      cache_write: 109929
      cost: 1.6778
---
# T-4382 The host API's threads.list and the MCP thread_get return each entry's actions

## Work

Criterion 3. It waits for T-4381, which puts the actions on the entry and in `threads.View`.

- `threads.list` (`flai/internal/hostapi/hostapi.go`) returns each entry's actions, each with `host_action` and `enabled` added from the method's spec (T-4380's lookup in `action_spec.go`) and the host's `Enabled` for the project (ADR-0402 § 1).
- `ThreadDetail` (`flai/internal/mcpserver/server.go`) carries them for `thread_get`. The entry's text, which a story's agent acts on, is unchanged and holds no `flai-actions` block.
- `flai thread show` prints each action's label and method after the entry's text; `--json` carries `actions` (ADR-0402 § 2).

## Done when

- Tests in `hostapi_test.go` and `server_test.go` read a thread whose entry has actions and find them in the answer, with `host_action` and `enabled` in `threads.list`, and the entry's text as written.
- A test in `thread_test.go` finds the label and method in `flai thread show`.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Revised by agent-S-1031: `host_action` and `enabled` are served here (ADR-0402 § 1), and `flai thread show` joins (§ 2).
