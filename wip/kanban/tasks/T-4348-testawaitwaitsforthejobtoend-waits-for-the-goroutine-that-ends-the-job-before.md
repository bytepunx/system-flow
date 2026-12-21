---
id: T-4348
type: task
nature: remediation
title: TestAwaitWaitsForTheJobToEnd waits for the goroutine that ends the job before it returns
status: done
parent: S-1024
owner: alex
created: 2026-12-20T22:03:21Z
updated: 2026-12-20T22:44:39Z
transitions:
  - to: ready
    at: 2026-12-20T22:08:43Z
    by: agent-S-1024
  - to: in-progress
    at: 2026-12-20T22:08:50Z
    by: agent-S-1024
  - to: done
    at: 2026-12-20T22:44:39Z
    by: agent-S-1024
stream: S-1024
tags: [flai, kluster, test]
touches: [flai/internal/kluster/request_test.go]
usage:
  source: log
  seconds: 2149
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 31
      output: 7906
      cache_read: 2082659
      cache_write: 139631
      cost: 1.5715
---
# T-4348 TestAwaitWaitsForTheJobToEnd waits for the goroutine that ends the job before it returns

## Work

I-0508: in `flai/internal/kluster/request_test.go`, `TestAwaitWaitsForTheJobToEnd` starts a goroutine that ends the job with `WriteAskedJob`. `atomicfile.WriteFile` renames the file, then syncs its folder. `Await` sees the ended job once the rename lands, so the test can return while the goroutine is still in the folder sync. `t.TempDir`'s cleanup then removes the folder, the sync fails, and the goroutine's `t.Errorf` fails the test.

- Reproduce the failure on main's test first. Run `GOMAXPROCS=1 go test -race -count=N -run '^TestAwaitWaitsForTheJobToEnd$' ./internal/kluster` in `flai/`, pinned with `taskset` to one CPU beside a busy-loop load on that CPU, as D-0492 records. If that load does not reproduce it, use S-0651's load: one CPU, 40 busy loops. Write the count and the failures in this task's Notes.
- Make the test wait for the goroutine before it returns: a `done` channel closed by the goroutine, or a `sync.WaitGroup`. Read it after the `Await` that sees the job end, and before the later `Await` calls, so no `t.Errorf` can come during cleanup.
- Leave `WriteAskedJob`, `Await`, and `atomicfile` unchanged: the production code is not at fault.
- Run the fixed test through the same stress run, at the same count and load, and write the result in this task's Notes.

Waits for no task: S-1024's other test fix changes a different file and package.

## Done when

- The stress run reproduced the failure on main's test, with the count and the failures in this task's Notes.
- The fixed test waits for its goroutine before it returns, and passes the same stress run.
- `flai test flai/internal/kluster/request_test.go` passes.

## Notes

- Fix: the goroutine closes a `written` channel, and the test waits on it right after the `Await` that sees the job end, before its checks and the later `Await` calls. No production code changed.
- Load alone did not reproduce I-0508 here. Main's race-built test, run as `taskset -c 22 env -u FLAI_STORY -u FLAI_STARTED_BY GOMAXPROCS=1 kluster-main.test -test.run '^TestAwaitWaitsForTheJobToEnd$' -test.count N` beside busy loops on CPU 22, failed 0 times in every run: 8 loops at count 200, 40 loops at counts 200 and 2000, `GOMAXPROCS=4` with 8 loops at 1000 and 40 loops at 2000, and with its temp folder on ext4 at 200 and 1000. On a local file system the rename and the folder sync are microseconds apart.
- The gap reproduced it. With `go test -overlay` standing in for `atomicfile.go` a copy that sleeps 100 ms between the rename and `syncDir` (kept in `bin/S-1024/ov4348`, never committed), main's test, also overlaid from `git show main:`, failed on its first run with I-0508's error: `panic: Log in goroutine after TestAwaitWaitsForTheJobToEnd has completed: end the job: ... is written, but syncing its folder failed, so a crash may undo it: open .../requests: no such file or directory`. The fixed test passed 5 of 5 with the same overlay.
- The fixed test passed the stress run too: 40 loops on CPU 22, `GOMAXPROCS=1`, count 2000, 0 failures.
- `flai test flai/internal/kluster/request_test.go` passed: gofmt, vet, golangci-lint, go-test.
