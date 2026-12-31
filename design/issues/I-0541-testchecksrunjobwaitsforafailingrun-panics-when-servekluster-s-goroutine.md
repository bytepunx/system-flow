---
id: I-0541
title: TestChecksRunJobWaitsForAFailingRun panics when serveKluster's goroutine reports after its test ended
class: defect
status: closed
count: 1
cost: 20m
first_reported: 2026-12-24T22:51:34Z
last_reported: 2026-12-24T22:51:34Z
updated: 2026-12-31T07:08:48Z
---

# I-0541 TestChecksRunJobWaitsForAFailingRun panics when serveKluster's goroutine reports after its test ended

## Description
TestChecksRunJobWaitsForAFailingRun panics when serveKluster's goroutine reports after its test ended

## Instances

### 2026-12-24T22:51:34Z
Story: S-1039.
S-1039's close-out (job S-1039-20261224T223306Z, at 144d9bf) stopped in the integration tier on flai/cmd/kluster_test.go:836 TestChecksRunJobWaitsForAFailingRun: "panic: Fail in goroutine after TestChecksRunJobWaitsForAPassingRun has completed". serveKluster's goroutine calls t.Errorf and keeps writing job states for up to five seconds, so it can outlive the test that started it, and under a loaded host (GOMAXPROCS=1, several close-outs at once) a late report panics the next test. S-1039 changes nothing in flai/cmd/kluster* or internal/kluster. The test should wait for its helper goroutine to end (a done channel or t.Cleanup) before it returns.

## Remediation

Story S-1110 remediates this issue, created from it at 2026-12-30T15:05:18Z.
Closed 2026-12-31T07:08:48Z: The six helpers that stand in for flai serve now end before the test that started them. The cause: atomicfile.WriteFile renames a job state into place and then syncs its folder, and the command under test saw the ended job at the rename, so the test could end, and its temporary folder go, before the sync; the sync failed, and the goroutine's t.Errorf panicked the test binary. serveKluster, serveKlusterIn, takeCloseOut, and takeResolve in flai/cmd, and takeKluster and takeCloseOut in flai/internal/mcpserver, now run through standIn, whose t.Cleanup stops the wait for a request nobody made and waits for the goroutine to return. TestFlaiServeStandInsEndBeforeTheirTest and TestFlaiServeStandInsStopWaitingWhenTheirTestEnds, in both packages, hold it. I-0508 was the same race in flai/internal/kluster, fixed before by S-1024.
