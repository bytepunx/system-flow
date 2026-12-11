---
id: T-3944
type: task
nature: remediation
title: Parse a notice log under its lock only when a cut is due
status: done
parent: S-0928
owner: alex
created: 2026-12-11T01:04:42Z
updated: 2026-12-11T01:11:10Z
transitions:
  - to: ready
    at: 2026-12-11T01:04:59Z
    by: agent-S-0928
  - to: in-progress
    at: 2026-12-11T01:05:00Z
    by: agent-S-0928
  - to: done
    at: 2026-12-11T01:11:10Z
    by: agent-S-0928
stream: S-0928
tags: []
touches: [flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go]
usage:
  source: log
  seconds: 370
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 3
      output: 890
      cache_read: 401305
      cache_write: 10978
      cost: 0.1859
---
# T-3944 Parse a notice log under its lock only when a cut is due

## Work

`appendKept` counts the log's lines under the lock, and reads and parses them only when there are enough for a cut. A test fails when an append that cuts nothing parses the log. Waits for nothing: it changes two files no other task touches.

## Done when

- `TestConcurrentRecordsAcrossACutLoseNoneOfTheNewest`, unchanged, passes with `go test -race -count=5` while other packages' tests run.
- The other tests of the notice logs pass unchanged.

## Notes
