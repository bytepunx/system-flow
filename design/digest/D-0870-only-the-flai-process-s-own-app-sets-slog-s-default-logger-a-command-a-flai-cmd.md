---
id: D-0870
title: "Only the flai process's own app sets slog's default logger: a command a flai/cmd test runs leaves it alone, so a test that reads what a package logs through the default uses newProcessApp and does not run in parallel"
kind: cause
sources: [I-0634, S-1145, S-1138]
topics: [testing, logging, flai, go, code]
paths: [flai/cmd/root.go, flai/cmd/root_test.go]
date: 2027-01-02
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0870 Only the flai process's own app sets slog's default logger: a command a flai/cmd test runs leaves it alone, so a test that reads what a package logs through the default uses newProcessApp and does not run in parallel

slog's default logger is one for the whole process. Each command a `flai/cmd` test ran used to set it to a logger that writes to that test's stderr buffer. A package with no logger of its own, such as `flai/internal/workitem`, logs through the default, so its warning could land in the buffer a parallel test was reading. S-1138's run of the race tier met this once, and the one race failed 40 tests (I-0634).

S-1145 fixed it. From I-0634's closing reason:

> In `flai/cmd/root.go`, only the app `Execute` runs, the flai process, calls `slog.SetDefault`. A command a test runs leaves the default logger alone, so what `workitem` or another package logs through it is never written to a test's stderr buffer.

What follows for a test in `flai/cmd`:

- A command run with `runIn` or `runCLI` does not show a package's warning on its stderr, so a test that looks for one there finds nothing.
- A test of such a warning runs the command through `newProcessApp`. It calls `keepDefaultLogger` first, which puts the default logger back when the test ends, and it does not call `t.Parallel`. `TestTheProcessesAppShowsWhatThePackagesLog` in `flai/cmd/root_test.go` is the example.

No test fails if `Execute` itself stops making the process's app, "since a test of `Execute` itself would need the real process" (`wip/archive/agents/S-1145.md`, Decisions).

Sources: I-0634; S-1145 (`wip/archive/agents/S-1145.md`, Decisions); S-1138.
