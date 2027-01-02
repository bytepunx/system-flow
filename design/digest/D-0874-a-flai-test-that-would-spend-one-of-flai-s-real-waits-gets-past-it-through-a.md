---
id: D-0874
title: A flai test that would spend one of flai's real waits gets past it through a seam only a test can reach, an unexported variable or, from another package, a one-method interface its runner has, never an exported variable
kind: decision
sources: [S-1240, I-0625, T-4962]
topics: [testing, go, flai, code]
paths: [flai/internal/storygit/indexlock.go, flai/cmd/release_lock_test.go, flai/internal/components/devserver.go, flai/internal/components/devserver_test.go]
date: 2027-01-02
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0874 A flai test that would spend one of flai's real waits gets past it through a seam only a test can reach, an unexported variable or, from another package, a one-method interface its runner has, never an exported variable

S-1240 made the tests quick that waited out flai's own intervals (I-0625), while flai itself waits as long as before. It used two seams.

For a test in another package than the wait, from its narrative (`wip/archive/agents/S-1240.md`, Decisions):

```text
`storygit.RunPastIndexLock` lets a runner do its waits itself, through an
interface of one method that no runner of flai's has. An exported variable
would have let any command shorten the waits. The test of `cmd` checks that
the waits come to 9.1 s, and `storygit`'s own test pins each of the eight.
```

The interface is `lockWaiter` in `flai/internal/storygit/indexlock.go`, and `heldLockRunner` in `flai/cmd/release_lock_test.go` has its method, which adds the waits up without spending them. A test of `storygit` fails if `execx.System`, the runner every command has, ever gets that method.

For a test in the same package, from the same Decisions:

```text
In `components`, the probe's time limit and the start of the deadline's timer
became variables that the package's tests set. Their values, and the order in
which flai asks, stay as they were.
```

So a later story that meets a test waiting out a real interval takes one of these, and keeps a test that pins the interval flai really uses.

Sources: S-1240 (`wip/archive/agents/S-1240.md`, Decisions), T-4962, I-0625.
