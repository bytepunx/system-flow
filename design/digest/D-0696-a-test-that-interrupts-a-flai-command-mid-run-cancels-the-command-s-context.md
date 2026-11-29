---
id: D-0696
title: A test that interrupts a flai command mid-run cancels the command's context through cobra's ExecuteContext once its tier has written a marker file, never SIGTERM to the test process, and the tier execs its long command so the cancel kills what holds the output pipe
kind: decision
sources: [S-0861, I-0430]
topics: [testing, verify, close-out, go]
paths: [flai/cmd/verify_test.go]
date: 2026-11-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0696 A test that interrupts a flai command mid-run cancels the command's context through cobra's ExecuteContext once its tier has written a marker file, never SIGTERM to the test process, and the tier execs its long command so the cancel kills what holds the output pipe

S-0861 remediated I-0430, a nil pointer panic in `flai verify --record-issues` when its close-out is interrupted. To reproduce the interruption in a parallel Go test, it recorded in its Decisions (`wip/archive/agents/S-0861.md`):

```text
The test cancels the command's context through cobra's ExecuteContext once the tier has written a marker file, rather than sending SIGTERM to the test process, which would reach every parallel test. The tier runs `exec sleep 30` so the cancel kills the process holding the output pipe.
```

The reason is that a signal to the test process reaches every test running in parallel with it, while a cancelled context stops only the command under test, as the close-out job's own cancel does. The test, `TestVerifyInterruptedUnderRecordIssuesReportsTheStop` in `flai/cmd/verify_test.go`, gives the fixture's tier `touch <marker>; exec sleep 30`, polls for the marker in a goroutine and then cancels, and runs the command through `runVerifyContext`, which calls `root.ExecuteContext(ctx)`. With `exec`, the shell is replaced by `sleep`, so the cancel kills the process that holds the output pipe and the run ends at once rather than waiting thirty seconds.

Sources: S-0861 (`wip/archive/agents/S-0861.md`, Decisions), I-0430.
