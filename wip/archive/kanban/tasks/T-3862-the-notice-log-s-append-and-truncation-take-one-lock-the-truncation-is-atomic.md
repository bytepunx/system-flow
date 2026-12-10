---
id: T-3862
type: task
nature: remediation
title: The notice log's append and truncation take one lock, the truncation is atomic, and their errors are not dropped
status: done
parent: S-0902
owner: alex
created: 2026-12-09T05:06:54Z
updated: 2026-12-10T02:57:37Z
transitions:
  - to: ready
    at: 2026-12-10T02:18:29Z
    by: system-flow
  - to: in-progress
    at: 2026-12-10T02:18:30Z
    by: system-flow
  - to: done
    at: 2026-12-10T02:57:37Z
    by: agent-S-0902
stream: S-0902
tags: [flai, concurrency]
touches: [flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go]
usage:
  source: log
  seconds: 2347
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 22
      output: 7084
      cache_read: 1448199
      cache_write: 87757
      cost: 0.9323
---
# T-3862 The notice log's append and truncation take one lock, the truncation is atomic, and their errors are not dropped

## Work

`Record` in `flai/internal/itemedit/notice.go` (51) reads the whole of `.flai-cache/edits.jsonl`, and at `2*keep` entries truncates it in place with `_ = os.WriteFile` (68), then appends through an `O_APPEND` writer (74, 79). Nothing locks it, so one process's truncation can drop another's append, or the two can interleave a torn line, and every error at 68, 75-77, and 79 is dropped. Its callers include `itemedit.go:769`, `forecasts.go:194`, `flai/cmd/touches.go:85`, `flai/cmd/accept_overlap.go:77`, and `claim.go:157-158`.

Take a lock on the log, `.flai-cache/edits.lock` through `filelock.Lock` with a bounded wait, around the read, the truncation, and the append. Write the truncation through `atomicfile.WriteFile`. Return the errors to the caller, or log them where the caller cannot act on them, rather than dropping them; keep a notice that fails from failing the edit it reports.

Waits for no other task: it changes only `notice.go` and its test.

## Done when

- [ ] `Record` holds `.flai-cache/edits.lock` across its read, truncation, and append, and the truncation is written atomically.
- [ ] No error in `notice.go` is assigned to `_` or ignored; each is returned or logged.
- [ ] A test in `flai/internal/itemedit/notice_test.go` records from concurrent goroutines across a truncation and finds every line whole and the newest `keep` entries kept.
- [ ] `scripts/flai-test.sh` passes for `flai/internal/itemedit`.

## Notes
