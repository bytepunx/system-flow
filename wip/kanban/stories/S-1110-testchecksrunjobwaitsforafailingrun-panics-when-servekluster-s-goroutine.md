---
id: S-1110
type: story
nature: remediation
title: TestChecksRunJobWaitsForAFailingRun panics when serveKluster's goroutine reports after its test ended
status: in-progress
owner: alex
created: 2026-12-30T15:05:18Z
updated: 2026-12-31T07:12:33Z
transitions:
  - to: ready
    at: 2026-12-31T05:17:11Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-31T06:57:45Z
    by: agent-S-1110
tags: [cli, tests]
topics: [testing]
touches: [flai/cmd/kluster_test.go, flai/cmd/kluster_container_test.go, flai/cmd/verify_test.go, flai/cmd/accept_resolve_test.go, flai/internal/mcpserver/kluster_test.go, flai/internal/mcpserver/verify_test.go, design/issues/I-0541-testchecksrunjobwaitsforafailingrun-panics-when-servekluster-s-goroutine.md, design/issues/summary.md, design/issues/I-0618-testinstalledflaioutputthatisnotaresultisanerror-fails-with-text-file-busy-when.md, design/issues/I-0619-goroutines-in-the-tests-of-the-mcp-server-and-flai-order-can-report-on-a-test.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 673
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-31
      test_runs: 4
      work: 8
  models:
    - model: claude-opus-5-6
      input: 26
      output: 119
      cache_read: 2390009
      cache_write: 296368
      cost: 2.1812
  strategic:
    - kind: planner
      seconds: 219
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 42
          output: 23963
          cache_read: 2833233
          cache_write: 300214
          cost: 3.4478
    - kind: orchestrator
      seconds: 147
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 22
          output: 102
          cache_read: 1305000
          cache_write: 157100
          cost: 1.8561
cost_of_delay:
  inputs:
    time_lost_per_cycle: 20m
    by: flai
    at: 2026-12-30T15:05:18Z
  value: 50
  by: planner-S-1110
  at: 2026-12-30T15:35:50Z
forecast:
  duration: 40m
  delivery: 2026-12-31T07:43:00Z
  basis: "Its own forecast of 40m; 1st in the pull order with an in-progress limit of 1, with nothing ahead of it."
  by: flai
  at: 2026-12-31T06:57:38Z
finalized:
  by: orchestrator
  at: 2026-12-30T15:45:01Z
---
# S-1110 TestChecksRunJobWaitsForAFailingRun panics when serveKluster's goroutine reports after its test ended

## Goal

This story remediates [I-0541](../../../design/issues/I-0541-testchecksrunjobwaitsforafailingrun-panics-when-servekluster-s-goroutine.md), "TestChecksRunJobWaitsForAFailingRun panics when serveKluster's goroutine reports after its test ended". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0541 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0541 is closed with `flai issue close I-0541 --reason` saying what fixed it

## Tasks
- T-4780 The flai serve stand-ins of flai/cmd's tests end before the test that started them
- T-4781 The flai serve stand-ins of the MCP server's tests end before the test that started them
- T-4782 I-0541 is closed, naming the cause, the helpers fixed, and the tests that hold it

## Notes

Cost of delay inputs set by flai from I-0541. time_lost_per_cycle 20m: 20m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-24T22:51:34Z, 5.7 days before this story; under one cycle counts as one).

### Planning

The cause, read from the code and not reproduced by the planner: `serveKluster`'s goroutine writes the ended job with `atomicfile.WriteFile`, which renames the file and then syncs its folder. The command under test sees the job at the rename, so the test can end and its temporary folder go before the sync. The sync fails, and the goroutine's `t.Errorf` panics the test binary. I-0508 was the same race in `flai/internal/kluster`, which S-1024 fixed by waiting for the goroutine.

The solution: each such helper registers a `t.Cleanup` that ends its wait for a request and waits for its goroutine to return. No code outside test files changes, so no design or user document does.

Five more helpers are written the same way and can panic the same way, so the story fixes all six: `serveKluster`, `serveKlusterIn`, `takeCloseOut`, and `takeResolve` in `flai/cmd`, and `takeKluster` and `takeCloseOut` in `flai/internal/mcpserver`. The orchestrator approved that scope on TH-1791.

The story declared no touches. Where each came from:

| Touch | Source |
|-------|--------|
| `flai/cmd/kluster_test.go` | Goal: holds `serveKluster`, which I-0541 names |
| `flai/cmd/kluster_container_test.go`, `flai/cmd/accept_resolve_test.go`, `flai/internal/mcpserver/kluster_test.go`, `flai/internal/mcpserver/verify_test.go` | Layout: each holds a helper written the same way |
| `flai/cmd/verify_test.go` | Layout, for its helper; co-change lists it too |
| The I-0541 file, `design/issues/summary.md` | Criterion 2: closing the issue writes both |

No touch is a folder. `flai/cmd/checks_test.go`, which holds the test the title names, is left out because its calls do not change. The rest that co-change lists is left out because no behaviour of flai changes.

- **Forecast, 40m:** raised from flai's 29m. S-1024 fixed this race in one test, and another race in a second test, in 69m of agent time. This story has one known cause and one fix, but six helpers, and it proves the fix with a widened race as S-1024 did.
- **Cost of delay, 50 USD a week:** flai's figure from the inputs, unchanged. The race is still on main, and one loss of 20m in its first week is all there is to go by.
- **No `after`:** the story reads no other open story's output. S-1101 also changes `flai/cmd/verify_test.go`, which a trial merge judges.
