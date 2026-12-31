---
id: T-4780
type: task
nature: remediation
title: The flai serve stand-ins of flai/cmd's tests end before the test that started them
status: done
parent: S-1110
owner: alex
created: 2026-12-30T15:35:03Z
updated: 2026-12-31T07:08:26Z
transitions:
  - to: ready
    at: 2026-12-31T06:59:03Z
    by: system-flow
  - to: in-progress
    at: 2026-12-31T06:59:03Z
    by: system-flow
  - to: done
    at: 2026-12-31T07:08:26Z
    by: agent-S-1110
stream: S-1110
tags: [cli, tests]
touches: [flai/cmd/kluster_test.go, flai/cmd/kluster_container_test.go, flai/cmd/verify_test.go, flai/cmd/accept_resolve_test.go]
usage:
  source: log
  seconds: 563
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
# T-4780 The flai serve stand-ins of flai/cmd's tests end before the test that started them

## Work

Waits for no task. It shares no file or Go package with the task on `flai/internal/mcpserver`, so the two can run together.

The cause: `atomicfile.WriteFile` renames the job state into place and then syncs its folder. The command under test sees the ended job at the rename, so the test can return and `t.TempDir` remove the folder before the sync. The sync then fails, and the goroutine calls `t.Errorf` on a test that has ended, which panics. I-0508 was the same race in one test of `flai/internal/kluster`.

Four helpers in this package start such a goroutine and let it go:

- `serveKluster` in `kluster_test.go`, the one I-0541 names
- `serveKlusterIn` in `kluster_container_test.go`
- `takeCloseOut` in `verify_test.go`
- `takeResolve` in `accept_resolve_test.go`

Make each end with its test:

1. Register a `t.Cleanup` that tells the goroutine to stop looking for a request and then waits for it to return. Put it in one small helper the four share, in `kluster_test.go`. Each helper is called after its test's `t.TempDir`, so its cleanup runs before the folder is removed.
2. Once a request is taken, let the goroutine write its answer and every job state before it ends. The stop only ends the wait for a request nobody made, so that such a test does not take the full five seconds.
3. Keep the signatures, the callers, and what the returned channel does. Say in each helper's comment that it ends before its test does.

Write the reproducing test first, and see it fail on the helpers as they are. A subtest that starts `serveKluster`, makes the request, receives it from the channel, and returns at once leaves the later job states unwritten today. Use a root made by the parent test, so that it outlives the subtest.

## Done when

- [ ] A test starts each of the four helpers in a subtest that returns as soon as its request is taken, and finds, once the subtest has ended, that the helper wrote its answer and, for the kluster helpers, its last job state
- [ ] That test failed for `serveKluster` before the fix, and the narrative says so
- [ ] A test covers the failure case of a request that never comes: the subtest ends well within the five seconds, and the channel is closed
- [ ] With a sleep put between `atomicfile`'s rename and its folder sync by `go test -overlay`, as I-0508's fix was shown, `TestChecksRunJobWaitsForAFailingRun` and `TestChecksRunJobWaitsForAPassingRun` pass, and the narrative records the run
- [ ] `flai test` passes on the changed files, and the tests of the four files pass under `-race`

## Notes
