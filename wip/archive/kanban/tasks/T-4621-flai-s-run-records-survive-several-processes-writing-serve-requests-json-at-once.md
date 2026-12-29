---
id: T-4621
type: task
nature: remediation
title: flai's run records survive several processes writing serve/requests.json at once
status: done
parent: S-1079
owner: alex
created: 2026-12-29T17:29:31Z
updated: 2026-12-29T18:21:10Z
transitions:
  - to: ready
    at: 2026-12-29T18:05:53Z
    by: system-flow
  - to: in-progress
    at: 2026-12-29T18:05:53Z
    by: system-flow
  - to: done
    at: 2026-12-29T18:21:10Z
    by: agent-S-1079
stream: S-1079
tags: [cli]
touches: [flai/internal/serve/requests.go, flai/internal/serve/requests_test.go, flai/internal/serve/serve.go, flai/internal/serve/restart_test.go, design/system/flai-cli.md]
usage:
  source: log
  seconds: 917
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 165
      output: 4750
      cache_read: 1406524
      cache_write: 44141
      cost: 0.7301
    - model: claude-sonnet-5-6
      input: 62
      output: 34569
      cache_read: 1828279
      cache_write: 287478
      cost: 1.2473
---
# T-4621 flai's run records survive several processes writing serve/requests.json at once

## Work

`Dir.Requests` in `flai/internal/serve/requests.go` takes `requestsMu`, a lock inside one process, and `Dir.write` in `flai/internal/serve/serve.go` writes every file through one fixed name, `<path>.tmp`. Two flai processes that record a run at the same moment write into the same temporary file, so the renamed file can end with bytes after its JSON. Each can also write back records it read before the other's, and lose one.

- Reproduce it first. Follow `TestAgentsStateKeepsEveryWriteOfManyProcesses` in `flai/internal/serve/restart_test.go`: several children of the test binary each add records of their own to one folder with `Requests`. `TestMain` there needs a second mode for this writer. The test must fail on today's code.
- In `Dir.write`, write through `atomicfile.WriteFile`, which makes a temporary file of its own for each write, with mode 0600. Every other file of the serve folder gets this too. It also syncs each write to disk, `state.json` at every look of flai serve included. If that slows the package's tests or the look noticeably, say so in the narrative and keep the unique name without the sync.
- In `Requests`, keep `requestsMu` and also hold `filelock.Lock` on `requests.json.lock` from the read to the write, as `updateReasonQueue` holds one for its file.
- When the lock cannot be had within its wait, return the error and do not call `change`. Do not use `lockFile`, which goes on without the lock: a lost record here means a write done twice, and the callers already refuse a write they cannot record.
- `filelock.Lock` creates a missing folder with mode 0755, and the serve folder is 0700. Make the folder with 0700 before taking the lock.
- Correct the comment on `Requests` that says a lock within the process is enough.
- In `design/system/flai-cli.md`, in the `flai serve enable|disable` row where it describes `serve/requests.json`, say that processes take turns by the lock file and that a lock not had refuses the write.

It waits for no other task. It shares no file with the task on flaiover's tests, so the two can run together.

## Done when

- A test with several processes writing through `Requests` finds every record and a file that parses. It fails on the code before the change.
- A test finds that a lock another holder keeps makes `Requests` return an error naming the lock file, with `change` not called and the records unchanged.
- A test finds a serve folder that `Requests` creates has mode 0700, and `requests.json` mode 0600.
- The existing tests of an unreadable `requests.json` still pass: a damaged file is still refused by name.
- `flai test` passes on the changed paths.

## Notes
