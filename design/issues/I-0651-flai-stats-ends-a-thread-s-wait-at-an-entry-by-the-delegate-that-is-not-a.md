---
id: I-0651
title: flai stats ends a thread's wait at an entry by the delegate that is not a decision
class: defect
status: open
count: 1
first_reported: 2027-01-02T09:05:23Z
last_reported: 2027-01-02T09:05:23Z
updated: 2027-01-02T09:05:23Z
---

# I-0651 flai stats ends a thread's wait at an entry by the delegate that is not a decision

## Description
flai stats ends a thread's wait at an entry by the delegate that is not a decision

## Instances

### 2027-01-02T09:05:23Z
Shown by TH-1847. `threadWait` in `flai/internal/metrics/waiting.go` stops the clock at the first entry by anybody else that is no recommendation and no leave. An entry that merely carries the author name delegate decides nothing, and the thread still awaits the operator, so its wait would read too short. flai refuses the delegate a plain reply, so such an entry comes only from a hand edit or a session outside flai's guard. The fix: skip such an entry, add a test, and say so in the row on a thread's wait in `design/system/metrics.md`, with an ADR, since that file is the contract with the dashboard.

## Remediation
