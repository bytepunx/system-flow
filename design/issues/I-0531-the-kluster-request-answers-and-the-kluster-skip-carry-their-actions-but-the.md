---
id: I-0531
title: The kluster request answers and the kluster skip carry their actions, but the host API refusal and the state step do not pass them on
class: defect
status: open
count: 1
cost: 10m
first_reported: 2026-12-24T07:42:26Z
last_reported: 2026-12-24T07:42:26Z
updated: 2027-01-02T08:59:17Z
---

# I-0531 The kluster request answers and the kluster skip carry their actions, but the host API refusal and the state step do not pass them on

## Description
The kluster request answers and the kluster skip carry their actions, but the host API refusal and the state step do not pass them on

## Instances

### 2026-12-24T07:42:26Z
Story: S-1033.
S-1033 gave kluster.Answer and AskedJob an actions field. answerRequest's refusals fill it with Turn on, Deploy, or Run the checks, and klusterSkipped returns its Turn on action beside its words. But hostapi's askServe turns a refused answer into a channel error from its words alone, and statejob.go calls klusterSkip, which drops the actions. So a dashboard Deploy or Run the checks that flai serve refuses shows no button, and neither does the lane's skipped kluster step. The fix is to copy Answer.Actions into the channel error's data (ADR-0402) and have statejob carry klusterSkipped's actions onto the thread it writes. Both are outside S-1033's touches: hostapi/kluster.go is S-1035's.

## Remediation

Story S-1158 remediates this issue, created from it at 2027-01-02T08:59:17Z.
