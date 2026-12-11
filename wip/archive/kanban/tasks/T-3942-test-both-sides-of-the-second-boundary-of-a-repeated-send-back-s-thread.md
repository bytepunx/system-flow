---
id: T-3942
type: task
nature: remediation
title: Test both sides of the second boundary of a repeated send back's thread
status: done
parent: S-0928
owner: alex
created: 2026-12-11T01:04:42Z
updated: 2026-12-11T01:10:44Z
transitions:
  - to: ready
    at: 2026-12-11T01:04:59Z
    by: agent-S-0928
  - to: in-progress
    at: 2026-12-11T01:04:59Z
    by: agent-S-0928
  - to: done
    at: 2026-12-11T01:10:44Z
    by: agent-S-0928
stream: S-0928
tags: []
touches: [flai/internal/sendback/sendback_test.go]
usage:
  source: log
  seconds: 345
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2
      output: 590
      cache_read: 265978
      cache_write: 7276
      cost: 0.1232
---
# T-3942 Test both sides of the second boundary of a repeated send back's thread

## Work

`TestEscalateAsksTheOperatorOnARepeatedSendBacksThread` gives `Thread` and `Escalate` fixed times instead of `time.Now()`, in two cases: both in one second, where the operator's entry joins the send back's, and either side of a second's boundary, where it stands alone. Waits for nothing: it changes one test file no other task touches.

## Done when

- Both cases pass, 200 runs in a row, and each says what the thread's entries are.

## Notes
