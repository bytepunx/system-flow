---
id: T-5020
type: task
nature: remediation
title: agent.test.ts checks what the hub heard once the hub has handled it, not after a fixed wait
status: done
parent: S-1160
owner: alex
created: 2027-01-02T11:25:03Z
updated: 2027-01-02T12:13:51Z
transitions:
  - to: ready
    at: 2027-01-02T12:12:33Z
    by: agent-S-1160
  - to: in-progress
    at: 2027-01-02T12:12:33Z
    by: agent-S-1160
  - to: done
    at: 2027-01-02T12:13:51Z
    by: agent-S-1160
stream: S-1160
tags: [dashboard, tests]
touches: [flaiover/src/lib/server/agent.test.ts]
after: [T-5019]
usage:
  source: log
  seconds: 78
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 4
      output: 1135
      cache_read: 654162
      cache_write: 15673
      cost: 0.2789
---
# T-5020 agent.test.ts checks what the hub heard once the hub has handled it, not after a fixed wait

## Work

It waits for T-5019, which changes the same file and the helpers these tests call.

The rest of the file's fixed waits come after a message rather than a close. The test sends the hub a notification, sleeps 50 ms, and compares everything the hub announced. On a loaded host the hub may not have read the message yet, so the test fails as those of I-0584 do.

- **Notifications.** Wait until the hub has handled what was sent, then compare as now. These are the tests that pass on flai's word of a changed file, an agent, a rebase and resolve job, a kluster job or a checks run, a run record, an assistant's turn, a template upgrade, and a rebase merge. Most of them send messages the hub must drop after the ones it announces, so a wait for the last announced one alone would go on before the dropped ones are read. Send a ping after the messages and wait for its pong: the dashboard's socket handles a connection's frames in order, so the pong says all of them were handled.
- **Two flais, one frozen.** In "replaces the one the project has when it does not answer", wait for the change the second flai sent to be announced, in place of 200 ms.
- **Requests.** Wait for flai to hold the request before its connection ends, in place of 20 ms, and for the `$/cancel` to reach it, in place of 30 ms.
- **Nothing happened.** "serves two projects over two connections at once" sleeps 30 ms and then checks that the first connection is still open after 50 ms more. Ask each connection for a pong, and check that the first is still open.

Leave the timers the tests give the registry as they are, such as `pingMs` and `probeMs`.

## Done when

- No test in the file sleeps a fixed time before it checks what the hub or flai did. A delay that stands for a loaded host, as in T-5019's tests, stays.
- Each notification test still fails when the hub announces a message it must drop. Check it once by hand, by letting one such message through in `agent.ts`, and do not commit that change.
- The tests of a request in flight still cover both failures: flai gone before it answers (502), and no answer in time (504, with its cancel).
- `flai test flaiover/src/lib/server/agent.test.ts` passes, and the file passes ten times in a row while the host is loaded.

## Notes
