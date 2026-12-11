---
id: T-3985
type: task
nature: feature
title: Keep harnesses by name per project in the host configuration and list Claude Code (Default) for every project
status: done
parent: S-0943
owner: alex
created: 2026-12-11T19:11:49Z
updated: 2026-12-11T20:38:01Z
transitions:
  - to: ready
    at: 2026-12-11T20:21:54Z
    by: agent-S-0943
  - to: in-progress
    at: 2026-12-11T20:21:55Z
    by: agent-S-0943
  - to: done
    at: 2026-12-11T20:38:01Z
    by: agent-S-0943
stream: S-0943
tags: [cli]
touches: [flai/internal/config/config.go, flai/internal/config/config_test.go, flai/internal/harness/harness_test.go, docs/operators/settings.md]
after: [T-3984]
usage:
  source: log
  seconds: 966
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 51
      output: 22629
      cache_read: 3106598
      cache_write: 144105
      cost: 1.9214
---
# T-3985 Keep harnesses by name per project in the host configuration and list Claude Code (Default) for every project

## Work

In `flai/internal/config/config.go`, give `HarnessHost` a `Type` and an `Enabled` flag and key a project's `Harnesses` by the operator's name; read an entry keyed by an adapter type with no `Type` as a harness of that name and type; make `ForProject` list `Claude Code (Default)` for every project, its settings the host-wide `claude-code` entry until the project sets its own; and add the writers for add, clone, enable, disable, and remove with their refusals (duplicate name, unknown type, removing `Claude Code (Default)`). In `flai/internal/harness/harness.go`, resolve a harness name to its adapter through its `Type`. Waits for T-3984, whose decision it implements.

## Done when

Table tests in `config_test.go` and `harness_test.go` cover the old type-keyed form, the seeded default and its overlay, each writer and each refusal, and `flai test` passes on the changed packages.

## Notes
