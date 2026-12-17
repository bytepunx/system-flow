---
id: I-0497
title: flai test and flai verify show only the first failure a Go test reports, and do not say there were more, so a table test with several wrong rows is fixed one row per run
class: efficiency
status: closed
count: 1
cost: 25m
first_reported: 2026-12-16T17:37:10Z
last_reported: 2026-12-16T17:37:10Z
updated: 2026-12-17T08:52:10Z
---

# I-0497 flai test and flai verify show only the first failure a Go test reports, and do not say there were more, so a table test with several wrong rows is fixed one row per run

## Description
flai test and flai verify show only the first failure a Go test reports, and do not say there were more, so a table test with several wrong rows is fixed one row per run

## Instances

### 2026-12-16T17:37:10Z
Story: S-0976.
S-0976: three rows of one table test in flai/internal/guard/npm_test.go expected the wrong refusal. Each run of the Go tier, seven to twelve minutes, named one of them. The finding is made from the first file:line a failing test prints and the lines indented under it (firstMatch and continuation in flai/internal/verify/gotest.go); the test's other t.Errorf lines are dropped and not counted in omitted. A count of the test's other failures, or each as a finding of its own within --max, would have shown all three at once.

## Remediation

Story S-0989 remediates this issue, created from it at 2026-12-17T08:26:31Z.
Closed 2026-12-17T08:52:10Z: S-0989: go-test-json gives each failure a failing Go test prints, its file:line and the lines indented under it, as a finding of its own, so flai test and flai verify name every wrong row of a table test in one run, within --max, which counts the rest (flai/internal/verify/gotest.go, TestGoTestGivesEachFailureOfATestAFindingOfItsOwn).
