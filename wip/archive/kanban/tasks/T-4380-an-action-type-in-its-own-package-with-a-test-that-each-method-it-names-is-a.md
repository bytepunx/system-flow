---
id: T-4380
type: task
nature: feature
title: An action type in its own package, with a test that each method it names is a registered host API write
status: done
parent: S-1031
owner: alex
created: 2026-12-23T03:50:12Z
updated: 2026-12-24T04:42:33Z
transitions:
  - to: ready
    at: 2026-12-24T04:27:40Z
    by: agent-S-1031
  - to: in-progress
    at: 2026-12-24T04:27:41Z
    by: agent-S-1031
  - to: done
    at: 2026-12-24T04:42:33Z
    by: agent-S-1031
stream: S-1031
tags: [cli]
touches: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/action_spec.go]
usage:
  source: log
  seconds: 892
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 589
      output: 16965
      cache_read: 4217475
      cache_write: 130421
      cost: 1.9905
---
# T-4380 An action type in its own package, with a test that each method it names is a registered host API write

## Work

Criterion 1. It waits for nothing in this story.

- Add `flai/internal/actions` (ADR-0402 § 1). `Action` holds `method`, `params` (without `project` and `request_id`), `label`, `follow` (`{kind, ...}`), and an optional `confirm`, with those JSON keys. The host action is not a field of the written action: the host API adds `host_action` and `enabled` when it serves one (T-4382). The package holds the follow vocabulary of ADR-0402 § 5 as constants.
- Give it a constructor for the first writer, **Rebase and resolve** on `accept.resolve` for a story, followed by kind `resolve` with `story`, and any other the story's writers use (`agent.restart` if T-4384 needs it), so writers do not spell methods by hand. Give it a list of every constructor's example action, for the contract test.
- The package must not import `hostapi` (which imports `threads`, which will import `actions`).
- In `flai/internal/hostapi/action_spec.go`, a function that finds a write method's spec across every spec table `writeMethods` joins, and gives the host action it needs. T-4382 uses it to add `host_action` when it serves an action.
- In `flai/internal/hostapi/contract_test.go`, a test that every action of `actions`' list names a registered write method (not a read), that its params with a request_id pass the spec's `build`, and that the host action the spec gives is the one the test expects.

## Done when

- The type, vocabulary, and constructors exist, with unit tests in `action_test.go` (JSON round trip, keys as the ADR names them).
- The contract test fails for an action whose method is not a registered write, or whose params the method refuses.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Revised by agent-S-1031 to ADR-0402: the host action is served, not written (§ 1), and the spec lookup lives in hostapi for T-4382.
