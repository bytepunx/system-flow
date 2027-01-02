---
id: D-0844
title: A flai Go test's helper goroutine that writes files or reports with t.Errorf is waited for in a t.Cleanup, as standIn does, since one that outlives its test panics the whole test binary (I-0541)
kind: cause
sources: [S-1110, I-0541, TH-1791, S-1024, I-0508, I-0619, S-1152, I-0632]
topics: [testing, go, flai, code]
paths: [flai/cmd/kluster_test.go, flai/internal/mcpserver/kluster_test.go, flai/internal/kluster/request_test.go, flai/internal/closeout/closeout_test.go]
date: 2026-12-31
status: active
absorbed_by: ""
asked_again: []
cited: [S-1152, T-4993, TH-1880]
---

# D-0844 A flai Go test's helper goroutine that writes files or reports with t.Errorf is waited for in a t.Cleanup, as standIn does, since one that outlives its test panics the whole test binary (I-0541)

S-1039's close-out stopped in the integration tier on `panic: Fail in goroutine after TestChecksRunJobWaitsForAPassingRun has completed`, though the story changed nothing near that test. S-1110 fixed the cause, as I-0541's Remediation gives it:

```text
atomicfile.WriteFile renames a job state into place and then syncs its
folder, and the command under test saw the ended job at the rename, so the
test could end, and its temporary folder go, before the sync; the sync
failed, and the goroutine's t.Errorf panicked the test binary.
```

I-0508 was the same race in `flai/internal/kluster`, which S-1024 fixed. So a test that sees a file its goroutine wrote does not know that the write has returned.

Six helpers that stand in for flai serve had the fault, and the orchestrator approved fixing all six on TH-1791, since they share one cause. They now run through `standIn`, whose `t.Cleanup` stops the wait for a request nobody made and then waits for the goroutine to return. There is one `standIn` in `flai/cmd/kluster_test.go` and one in `flai/internal/mcpserver/kluster_test.go`. S-1110 kept the two copies: "sharing it needs a test package of its own, which a few lines do not merit" (`wip/archive/agents/S-1110.md`, Decisions).

A new test in either package that stands in for flai serve uses that package's `standIn`. Another helper that starts a goroutine waits for it in the same way. Receiving the goroutine's result in the test's body is not enough: a test that fails first never reaches the receive. I-0619, open on 2026-12-31, lists goroutines of the MCP server's and `flai order`'s tests that still have this fault. None had been seen to fail.

S-1152, which fixed I-0632, brought two more stand-ins under this rule: `serve` in `flai/internal/kluster/request_test.go` and `take` in `flai/internal/closeout/closeout_test.go`. Each looks for the request until its test ends, and the test's cleanup waits for it to return. `TestAServeNobodyAsksStopsWithItsTest` and `TestATakeNobodyAsksStopsWithItsTest` hold that. Each package again keeps its own copy, for the reason S-1110 gave (`wip/archive/agents/S-1152.md`, Decisions).

Sources: S-1110 (`wip/archive/agents/S-1110.md`, Decisions); I-0541; TH-1791; S-1024; I-0508; I-0619; S-1152; I-0632.
