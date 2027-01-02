---
id: T-4954
type: task
nature: remediation
title: HostPanel's restart, upgrade, deploy, and stop tests wait for what they assert, with a slow poll that reproduces the failure
status: done
parent: S-1146
owner: alex
created: 2027-01-02T09:04:21Z
updated: 2027-01-02T09:12:09Z
transitions:
  - to: ready
    at: 2027-01-02T09:10:13Z
    by: agent-S-1146
  - to: in-progress
    at: 2027-01-02T09:10:14Z
    by: agent-S-1146
  - to: done
    at: 2027-01-02T09:12:09Z
    by: agent-S-1146
stream: S-1146
tags: [flaiover, tests]
touches: [flaiover/src/lib/components/HostPanel.svelte.test.ts]
usage:
  source: log
  seconds: 115
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 5
      output: 789
      cache_read: 822395
      cache_write: 11741
      cost: 0.2742
    - model: claude-sonnet-5-6
      input: 10
      output: 6162
      cache_read: 190935
      cache_write: 77219
      cost: 0.2738
---
# T-4954 HostPanel's restart, upgrade, deploy, and stop tests wait for what they assert, with a slow poll that reproduces the failure

## Work

Four tests in `flaiover/src/lib/components/HostPanel.svelte.test.ts` run the panel on real timers cut short by the `fast` props, then assert after a fixed 20 ms, `settleThrough(20)`:

- "treats a restart that drops the connection as proceeding, then reports what reconnected"
- "says what changed when an upgrade reconnects to a different version"
- "treats a stop that drops the connection as the container genuinely gone, not a failure"
- "deploys a chosen release once confirmed, saying it lasts until the next Upgrade, and reconnects"

Two things go wrong on a loaded machine. A 5 ms timer can take longer than the 20 ms, so the test reads the page before the message is drawn. And `fast` gives up after 50 ms, which `waitForReconnect` in `HostPanel.svelte` measures with `Date.now()`, so the panel can report "Did not reconnect within a minute." before the test has set the answer it waits for. Waiting longer for the message does not fix the second.

S-0264 fixed the same fault in `HostProcesses.svelte.test.ts` beside it. Follow that file: its `eventually`, `slowly`, `fast`, and `short`.

- Write the reproduction first. After a restart whose POST never resolves, the first poll fails late, after more than 50 ms, and the next poll answers. Run it with the waits and the 50 ms give-up as they are, and see it fail.
- Add `eventually`, which runs `flushSync` and the assertion through `vi.waitFor` with a timeout of 4 s and an interval of 5 ms. Use it for the outcome each of the four tests waits for, and in the two give-up tests, which write the same `vi.waitFor` out.
- Give `fast` a give-up of 3000 ms. Give the two "offers Check again" tests, which need the panel to give up, a `short` set of props with the 50 ms one.
- Delete `settleThrough` once nothing uses it. Leave `settle` as it is: it counts turns of the event loop, not milliseconds.
- Keep the comment that says why these tests use real timers, and add why the give-up is seconds away, naming I-0557.

Leave `HostPanel.svelte` as it is: it already takes its timings as props. If the reproduction shows a fault in the panel itself, say so in the narrative and add its path to this task's touches.

It waits for no task.

## Done when

- The reproduction is in the file. The narrative records that it failed with the old waits and give-up, and passes now.
- No test in the file asserts after a fixed number of milliseconds, and `settleThrough` is gone.
- The success cases still assert every message they assert today: for the restart, the upgrade, the deployed release, and the stop of the last project.
- The failure cases still hold: a wait in which every poll is refused and one in which every poll fails on the network both give up, and both offer Check again.
- The file passes three times in a row by itself.
- `flai test` passes on the file.

## Notes
