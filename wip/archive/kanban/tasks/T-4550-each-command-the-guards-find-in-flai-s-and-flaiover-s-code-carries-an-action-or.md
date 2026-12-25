---
id: T-4550
type: task
nature: improvement
title: Each command the guards find in flai's and flaiover's code carries an action or names no command
status: done
parent: S-1047
owner: alex
created: 2026-12-25T08:05:05Z
updated: 2026-12-25T08:26:03Z
transitions:
  - to: ready
    at: 2026-12-25T08:05:08Z
    by: agent-S-1047
  - to: in-progress
    at: 2026-12-25T08:05:19Z
    by: agent-S-1047
  - to: done
    at: 2026-12-25T08:26:03Z
    by: agent-S-1047
stream: S-1047
tags: [cli, dashboard]
touches: [flai/cmd/host_prune.go, flai/cmd/image.go, flai/cmd/release_publish_suites.go, flai/internal/hostapi/settings.go, flai/internal/hostapi/writes_items.go, flai/internal/serve/assistant.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/orchestrate_hold_test.go, flai/internal/serve/role.go, flaiover/src/lib/storyagents.ts]
usage:
  source: log
  seconds: 1244
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 16
      output: 8889
      cache_read: 1236817
      cache_write: 81020
      cost: 0.8723
---
# T-4550 Each command the guards find in flai's and flaiover's code carries an action or names no command

## Work

Criterion 3: the guards of T-4453 and T-4454 pass on the tree. It settles the findings that are not shell-list rows (T-4455 writes those):

- Prose that names a command it does not ask the operator to type is reworded so it names none: the guard setting in `hostapi/settings.go`, the archive refusal in `hostapi/writes_items.go`, the role file refusal in `serve/role.go`, the assistant's delete refusal in `serve/assistant.go`, the orchestrator's hold refusal in `serve/orchestrate_hold.go`, and the prune failure in `cmd/host_prune.go`.
- A refusal whose step has an action already gets it: `cmd/image.go`'s stale images get `actions.MakeImages`, and `cmd/release_publish_suites.go`'s failed publish suite gets `actions.Publish`.
- Text in flaiover that the strict guard finds and that has an action or needs no command is settled the same way.

It waits for nothing: the guards' findings are known.

## Done when

- `flai test` on the changed paths passes.
- The guards report none of these findings.

## Notes

Written by agent-S-1047 once the guards' first runs listed their findings.
