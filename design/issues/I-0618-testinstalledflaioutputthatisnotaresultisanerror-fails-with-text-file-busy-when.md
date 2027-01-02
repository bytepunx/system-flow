---
id: I-0618
title: TestInstalledFlaiOutputThatIsNotAResultIsAnError fails with text file busy when a parallel test forks while its fake flai is written
class: defect
status: open
count: 1
cost: 5m
first_reported: 2026-12-31T07:12:32Z
last_reported: 2026-12-31T07:12:32Z
updated: 2027-01-02T08:59:54Z
---

# I-0618 TestInstalledFlaiOutputThatIsNotAResultIsAnError fails with text file busy when a parallel test forks while its fake flai is written

## Description
TestInstalledFlaiOutputThatIsNotAResultIsAnError fails with text file busy when a parallel test forks while its fake flai is written

## Instances

### 2026-12-31T07:12:32Z
Story: S-1110.
S-1110's close-out (job S-1110-20261231T070900Z, at a9baf82) stopped in the go-test tier on flai/internal/mcpserver/installed_test.go:285: fork/exec of the fake flai the test had just written failed with text file busy. The likely cause, not proven: a parallel test forks while newFakeFlai still holds the script open for writing, so the child keeps the descriptor until its exec, and running the script fails meanwhile. The story does not change that test or newFakeFlai. The same tier had passed on the same code minutes before, and the close-out was asked for again.

## Remediation

Story S-1190 remediates this issue, created from it at 2027-01-02T08:59:54Z.
