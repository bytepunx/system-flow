---
id: T-4781
type: task
nature: remediation
title: The flai serve stand-ins of the MCP server's tests end before the test that started them
status: done
parent: S-1110
owner: alex
created: 2026-12-30T15:35:08Z
updated: 2026-12-31T07:08:33Z
transitions:
  - to: ready
    at: 2026-12-31T06:59:04Z
    by: system-flow
  - to: in-progress
    at: 2026-12-31T06:59:04Z
    by: system-flow
  - to: done
    at: 2026-12-31T07:08:33Z
    by: agent-S-1110
stream: S-1110
tags: [cli, tests]
touches: [flai/internal/mcpserver/kluster_test.go, flai/internal/mcpserver/verify_test.go]
usage:
  source: log
  seconds: 569
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 5
      output: 2479
      cache_read: 719108
      cache_write: 29080
      cost: 0.4261
---
# T-4781 The flai serve stand-ins of the MCP server's tests end before the test that started them

## Work

Waits for no task. It shares no file or Go package with the task on `flai/cmd`, so the two can run together.

`takeKluster` in `kluster_test.go` is a copy of `flai/cmd`'s `serveKluster`, and `takeCloseOut` in `verify_test.go` is a copy of the one there. Each starts a goroutine that writes through `atomicfile.WriteFile` and calls `t.Errorf`, and neither waits for it, so each can panic a later test as I-0541 describes.

Make each end with its test, as the `flai/cmd` task does: a `t.Cleanup` that stops the wait for a request nobody made, lets a taken request's answer and job states be written, and waits for the goroutine to return. Put it in one small helper the two share, in `kluster_test.go`. A test helper cannot be shared between the two packages without a package of its own, which a few lines do not merit.

Some of these tests are parallel. The cleanup belongs to the test that called the helper, so it holds up no other. Keep the signatures and the callers.

## Done when

- [ ] A test starts each of the two helpers in a subtest that returns as soon as its request is taken, and finds, once the subtest has ended, that the helper wrote its answer and, for `takeKluster`, its last job state
- [ ] A test covers the failure case of a request that never comes: the subtest ends well within the five seconds, and the channel is closed
- [ ] `flai test` passes on the changed files, and the tests of the two files pass under `-race`

## Notes
