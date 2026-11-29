---
id: T-3674
type: task
nature: remediation
title: "Reproduce the panic: a test that interrupts a verify run under --record-issues"
status: done
parent: S-0861
owner: alex
created: 2026-11-29T08:28:28Z
updated: 2026-11-29T08:34:20Z
transitions:
  - to: ready
    at: 2026-11-29T08:30:03Z
    by: system-flow
  - to: in-progress
    at: 2026-11-29T08:30:03Z
    by: system-flow
  - to: done
    at: 2026-11-29T08:34:20Z
    by: agent-S-0861
stream: S-0861
tags: [flai, verify, test]
touches: [flai/cmd/verify_test.go]
usage:
  source: log
  seconds: 257
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 10
      output: 901
      cache_read: 1101946
      cache_write: 11860
      cost: 0.3333
---
# T-3674 Reproduce the panic: a test that interrupts a verify run under --record-issues

## Work

Add a test to `flai/cmd/verify_test.go` that runs `flai verify S-nnnn --record-issues` on a `verifyFixture` story and cancels the run's context while a tier runs, as the close-out job's cancel and a SIGTERM do. Give `runVerify`, or a sibling helper, a context the test can cancel (`root.ExecuteContext`), and a tier script that blocks until it is cancelled, so the run stops at that tier. The test expects exit `exitVerifyUnusable`, the error "the run was stopped before it finished" with the run's own error after it, the text "stopped at <tier> (interrupted)", and no panic. Add the same case without `--record-issues`, which passes today, so the two differ only in the flag.

This task waits for none: it is the first layer.

## Done when

- The new test fails on the current `verify.go` with the nil pointer dereference I-0430 describes, and its sibling without `--record-issues` passes.
- `flai test flai/cmd/verify_test.go` passes but for that test.

## Notes
