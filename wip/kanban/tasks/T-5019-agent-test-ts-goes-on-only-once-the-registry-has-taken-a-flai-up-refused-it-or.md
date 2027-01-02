---
id: T-5019
type: task
nature: remediation
title: agent.test.ts goes on only once the registry has taken a flai up, refused it, or let it go
status: done
parent: S-1160
owner: alex
created: 2027-01-02T11:24:53Z
updated: 2027-01-02T12:12:05Z
transitions:
  - to: ready
    at: 2027-01-02T12:06:49Z
    by: agent-S-1160
  - to: in-progress
    at: 2027-01-02T12:06:49Z
    by: agent-S-1160
  - to: done
    at: 2027-01-02T12:12:05Z
    by: agent-S-1160
stream: S-1160
tags: [dashboard, tests]
touches: [flaiover/src/lib/server/agent.test.ts]
usage:
  source: log
  seconds: 316
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 8
      output: 2111
      cache_read: 1216677
      cache_write: 29151
      cost: 0.5188
    - model: claude-sonnet-5-6
      input: 18
      output: 12316
      cache_read: 467512
      cache_write: 135637
      cost: 0.509
---
# T-5019 agent.test.ts goes on only once the registry has taken a flai up, refused it, or let it go

## Work

It waits for none. It changes the test file alone: the registry in `agent.ts` is not at fault.

The registry lowers its count of unproven connections, and a hub drops its flai, on the dashboard's own `close` event. On a loaded host that can come after the client's, which is all the tests wait for. `connect` has the same fault at the other end: it goes on 30 ms after its proof, whatever the registry has done.

- **`connect`** resolves once the project's hub says it is connected, or once the connection has closed, as it does for a flai that is refused. When neither comes within about 4 s, below vitest's 5 s limit, it ends the connection and rejects with an error naming the project. Read the hub with `registry.peek`, not `registry.hub`, since `hub` makes the project known and some tests check which projects are. `serve` can keep each registry by its URL, so that the calls to `connect` stay as they are.
- **`sayHello`** resolves once the registry no longer counts the connection as unproven. Read its private `unproven` count through a cast, as the file reads `_receiver`. Do not raise `maxUnproven` instead: that hides the race for these tests only.
- **After a close**, each test waits for what it asserts with `vi.waitFor`, or for the hub to say it is not connected, in place of 20, 30, 50, or 200 ms. These are the tests on a repository offered for import, a project its flai said was removed, two projects at once, a flai older than the dashboard, the methods a flai offered, a flai that stops answering pings, the `gone` event, and, under `FLAIOVER_ALLOW_UNSIGNED`, the two that disconnect a flai.
- **Before a second flai connects** for a project whose first has closed, wait until the hub has dropped the first. `connect` otherwise finds the hub still connected and goes on at once. "adopts a newer connection at once when the one the project had has closed" needs this too, and waits for nothing today.

Give each `vi.waitFor` a timeout of about 4 s, since its default of 1 s can run out on a loaded host.

To reproduce the fault without load, have the registry hear each `close` 300 ms late, such as by wrapping the server's socket in a spy on `AgentRegistry.prototype.handshake`. For `connect`, delay `AgentHub.prototype.adopt`, as `projects.test.ts` does.

## Done when

- With each `close` heard 300 ms late, a test says hello more times in a row than the registry allows unproven, and none is refused with 429. It fails on the old `sayHello`.
- With each `close` heard 300 ms late, a test shows a candidate that closed leaving the registry's list. It fails on the old 20 ms wait.
- With `adopt` delayed well past 30 ms, a test shows the project connected when `connect` resolves. It fails on the old 30 ms wait.
- A test shows `connect` rejecting, naming the project, when the registry never takes the flai up.
- The tests of a refused flai still pass: a wrong credential, no project named, a project already held, an `Origin`, another path, and no credential.
- No test in the file waits a fixed time after a connection closes.
- `flai test flaiover/src/lib/server/agent.test.ts` passes, and the file passes ten times in a row while the host is loaded.

## Notes
