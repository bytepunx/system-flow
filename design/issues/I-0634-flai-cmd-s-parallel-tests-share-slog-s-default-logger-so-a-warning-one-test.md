---
id: I-0634
title: flai/cmd's parallel tests share slog's default logger, so a warning one test logs is written to another test's buffer and the race tier fails now and then
class: defect
status: open
count: 1
cost: 20m
first_reported: 2027-01-01T14:50:55Z
last_reported: 2027-01-01T14:50:55Z
updated: 2027-01-02T08:59:03Z
---

# I-0634 flai/cmd's parallel tests share slog's default logger, so a warning one test logs is written to another test's buffer and the race tier fails now and then

## Description
flai/cmd's parallel tests share slog's default logger, so a warning one test logs is written to another test's buffer and the race tier fails now and then

## Instances

### 2027-01-01T14:50:55Z
Story: S-1138.
Found by S-1138's run of the race tier on 2202a5c75. Each command a test runs calls slog.SetDefault(a.log) (flai/cmd/root.go:122), whose handler writes to that test's stderr buffer. warnUnknownRules (flai/internal/workitem/unknown.go:113) logs to slog.Default(), so TestFormulaStopNamesTheRulesItSkips wrote to the buffer TestDashboardPushKeyIsRetired was reading. The one race failed 40 tests of the package, each with 'race detected during execution of test'. The warning also lands in the wrong test's output. S-1138 changes none of that code, and a run on an earlier commit of its branch passed. A fix gives workitem the logger of the command that opens the repository, or has the tests' app leave the default logger alone.

## Remediation

Story S-1145 remediates this issue, created from it at 2027-01-02T08:59:03Z.
