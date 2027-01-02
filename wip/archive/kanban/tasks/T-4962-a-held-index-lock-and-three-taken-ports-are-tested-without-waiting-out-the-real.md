---
id: T-4962
type: task
nature: improvement
title: A held index lock and three taken ports are tested without waiting out the real intervals
status: done
parent: S-1240
owner: alex
created: 2027-01-02T09:27:21Z
updated: 2027-01-02T10:22:20Z
transitions:
  - to: ready
    at: 2027-01-02T09:53:01Z
    by: agent-S-1240
  - to: in-progress
    at: 2027-01-02T09:53:02Z
    by: agent-S-1240
  - to: done
    at: 2027-01-02T10:22:20Z
    by: agent-S-1240
stream: S-1240
tags: [cli]
touches: [flai/cmd/release_lock_test.go, flai/internal/storygit/indexlock.go, flai/internal/storygit/indexlock_test.go, flai/internal/components/devserver.go, flai/internal/components/devserver_test.go]
usage:
  source: log
  seconds: 1758
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1536
      output: 10717
      cache_read: 1181874
      cache_write: 113982
      cost: 1.1648
---
# T-4962 A held index lock and three taken ports are tested without waiting out the real intervals

## Work

Criterion 2, and its part of criterion 4. It waits for nothing.

- **The index lock.** `TestReleasePendingFailsWhenTheIndexLockStaysHeld` in `flai/cmd` waits about 10 s, all the waits in `indexLockWaits` of `flai/internal/storygit/indexlock.go`. The tests of `storygit` already shorten them, but the variable is not exported, so a test of `cmd` cannot. Give the test a way to shorten them that no command can use by accident. Otherwise, leave the whole wait to `storygit`'s own test, and have the test of `cmd` check what it alone covers: that nothing is tagged or pushed, and the words.
- **The ports.** `TestStartDevServerGivesUpAfterThreePortsAllTaken` in `flai/internal/components` takes about 20 s for three ports. The port is held by a listener that accepts a connection and never answers, so each probe runs to `probeTimeout`, 2 s, before flai looks whether vite has exited. Find where the rest goes. Make the wait one a test can shorten, or have `await` stop as soon as vite has exited, if that keeps what it reports.
- **The other three slow tests of `components`** took about 11 s together. Name them from `go test -json`, and do the same where they only wait.

The intervals flai itself uses stay as they are. `StartDevServer` may end sooner than today when vite has exited, and never later.

## Done when

- The test of `cmd` takes under 2 s, and the one of the three ports under 3 s.
- Tests still cover a lock held throughout, one held for a moment, and a git failure that is not the lock.
- Tests still cover a vite whose port was taken once, one whose three ports were all taken, one that exits early, one that does not answer in time, one that is still starting when its context ends, and another server that answers on its port.
- The tests of `./internal/components`, `./internal/storygit`, and `./cmd` pass, those that need real git too. The first two pass ten times in a row.

## Notes

- I-0625 has the measures.
- S-1241 moves `release_lock_test.go` out of `cmd` later. The way to shorten the waits must work from there too.
