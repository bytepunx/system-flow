---
id: T-4161
type: task
nature: improvement
title: go-test-json gives each failure a failing Go test prints as a finding of its own
status: done
parent: S-0989
owner: alex
created: 2026-12-17T08:31:08Z
updated: 2026-12-17T08:51:28Z
transitions:
  - to: ready
    at: 2026-12-17T08:38:03Z
    by: agent-S-0989
  - to: in-progress
    at: 2026-12-17T08:38:04Z
    by: agent-S-0989
  - to: done
    at: 2026-12-17T08:51:28Z
    by: agent-S-0989
stream: S-0989
tags: [flai, testing]
touches: [flai/internal/verify/gotest.go, flai/internal/verify/parse_test.go, flai/internal/verify/testdata/go-test-errors.json]
usage:
  source: log
  seconds: 804
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 22
      output: 3751
      cache_read: 2480996
      cache_write: 62756
      cost: 1.0734
---
# T-4161 go-test-json gives each failure a failing Go test prints as a finding of its own

## Work

`goTest.testFailed` in `flai/internal/verify/gotest.go` makes one finding from a failed test: the first line `testLine` matches (`firstMatch`) and the lines indented under it (`continuation`). The test's other `t.Errorf` lines are dropped, and the tier's `Omitted` does not count them (I-0497: three wrong rows of one table test in `flai/internal/guard/npm_test.go` took three runs of the Go tier, seven to twelve minutes each).

Make `testFailed` give a finding for each failure line the test printed, in order: each line `testLine` matches at the first match's indent, with its file, line, and the lines indented under it, placed as the first is placed today (the package's own file, else the stack frame, else the package's directory). A deeper-indented line inside a failure's message that looks like `file.go:N:` stays part of that message, not a finding of its own. Two failures at the same `file:line`, as a loop's `t.Errorf` gives, are two findings with their own messages. The panic and package-message fallbacks stay one finding. A parent test whose subtest failed still adds nothing. `Run` and `fix.go` already cap the findings at `--max` and count the rest in `Omitted`, so the text answer's `… n more findings left out` line covers what the cap leaves out with no change there.

Add `testdata/go-test-errors.json`, `go test -json` output of one test without subtests that fails three times, two of them at one line, with a continuation line under one and a deeper-indented `x.go:1:` line in a message, and a case for it in `parse_test.go`'s table, beside `go-test.json`.

It waits for no task.

## Done when

- The new case in `parse_test.go` gets three findings for the test, each with its own line and message, and fails against the current `testFailed`.
- The existing `go-test.json`, `go-test-crash.json`, and `go-test-timeout.json` cases pass unchanged.
- `flai test flai/internal/verify` passes.

## Notes
