---
id: T-4037
type: task
nature: feature
title: Add the host methods assistant.list, get, send, read, and delete
status: done
parent: S-0954
owner: alex
created: 2026-12-11T19:16:20Z
updated: 2026-12-13T01:56:38Z
transitions:
  - to: ready
    at: 2026-12-13T01:20:53Z
    by: agent-S-0954
  - to: in-progress
    at: 2026-12-13T01:20:53Z
    by: agent-S-0954
  - to: done
    at: 2026-12-13T01:56:38Z
    by: agent-S-0954
stream: S-0954
tags: [cli]
touches: [flai/internal/hostapi/assistant.go, flai/internal/hostapi/assistant_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/guardreads_test.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md]
usage:
  source: log
  seconds: 2145
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2569
      output: 40399
      cache_read: 6002619
      cache_write: 414532
      cost: 4.4077
---
# T-4037 Add the host methods assistant.list, get, send, read, and delete

## Work

Write `flai/internal/hostapi/assistant.go` with the five methods as ADR-0374 §1 and §2 say. The reads `assistant.list` and `assistant.get` are answered in flai serve's process from the store (`internal/assistant`, at `<ServeDir>/assistant/<project key>`), list answering `{on, why, conversations}`. The writes `assistant.send`, `assistant.read`, and `assistant.delete` go under the `assistant` host action. hostapi cannot import serve, so send, delete, and the on-check reach serve through a new `Host` field, an interface declared in `writes_actions.go` that T-4061 implements in serve; read marks the store itself. Register them where the other methods are registered (`hostapi.go`, `writes_methods.go`, `writes_host.go`, whichever fits). They join the lists a new host method joins (D-0612): `writes_test.go`'s tables, `guardreads_test.go` (not `guard.HostAPIReads`: no agent reads the operator's conversations, ADR-0374 §1), flaiover's `REQUIRED_METHODS` in `agent.ts`, which `contract_test.go` checks, and the `flai hostapi` row of `design/system/flai-cli.md`.

## Done when

`assistant_test.go` and the contract test cover each method with a fake `Host` field, the action off, list while off, and the refused delete and send while a turn runs, and `flai test` passes on `flai/internal/hostapi`.

## Notes
