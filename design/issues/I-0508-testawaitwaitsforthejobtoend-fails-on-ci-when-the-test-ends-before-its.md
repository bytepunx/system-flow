---
id: I-0508
title: TestAwaitWaitsForTheJobToEnd fails on CI when the test ends before its goroutine's write syncs the requests folder
class: defect
status: closed
count: 1
cost: 30m
first_reported: 2026-12-20T22:00:08Z
last_reported: 2026-12-20T22:00:08Z
updated: 2026-12-20T22:45:19Z
---

# I-0508 TestAwaitWaitsForTheJobToEnd fails on CI when the test ends before its goroutine's write syncs the requests folder

## Description
TestAwaitWaitsForTheJobToEnd fails on CI when the test ends before its goroutine's write syncs the requests folder

## Instances

### 2026-12-20T22:00:08Z
The verify job of release flai for tag flai/v1.135.1 (run 50631999902, commit e58208021) failed, so the release was not published. Error at request_test.go:479: "end the job: ... is written, but syncing its folder failed ... open .../.flai-cache/kluster/requests: no such file or directory". The cause: atomicfile.WriteFile renames the job file and then syncs its folder. Await sees the ended job as soon as the rename lands and returns. The test's last two Awaits fail at once, so the test returns, t.TempDir's cleanup removes the folder, and the goroutine's folder sync then fails and calls t.Errorf during cleanup. The fix: have the test wait for the goroutine (a done channel or a WaitGroup) before it returns.

## Remediation
Closed 2026-12-20T22:45:19Z: S-1024 (T-4348): TestAwaitWaitsForTheJobToEnd now waits for the goroutine that ends the job, through a channel it closes, before its checks and the later Await calls, so no t.Errorf can come during t.TempDir's cleanup. Load alone did not reproduce it on this host: main's test, race-built and run with GOMAXPROCS=1 -count up to 2000 pinned to one CPU beside 8 or 40 busy loops, failed 0 times. Widening the gap did: with go test -overlay putting a 100 ms sleep between atomicfile's rename and its folder sync, main's test failed at once with this issue's error (syncing its folder failed: no such file or directory), and the fixed test passed 5 of 5. The fixed test also passed the stress run, 40 loops on one CPU, GOMAXPROCS=1, count 2000, 0 failures.
