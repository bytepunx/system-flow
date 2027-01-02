---
id: I-0530
title: The image refusals carry Make the image as an action, but a refused agent start, close-out, or checks run passes the action to no thread, run record, or refusal data, so the dashboard draws no button for it
class: efficiency
status: open
count: 1
cost: 10m
first_reported: 2026-12-24T06:55:35Z
last_reported: 2026-12-24T06:55:35Z
updated: 2027-01-02T08:59:15Z
---

# I-0530 The image refusals carry Make the image as an action, but a refused agent start, close-out, or checks run passes the action to no thread, run record, or refusal data, so the dashboard draws no button for it

## Description
The image refusals carry Make the image as an action, but a refused agent start, close-out, or checks run passes the action to no thread, run record, or refusal data, so the dashboard draws no button for it

## Instances

### 2026-12-24T06:55:35Z
Story: S-1033.
S-1033 gave ImageJobError and the missing-image refusals of container.go (byHand, containerImageJudged) an Actions() method with Make the image (images.ensure). None of them opens a thread: a refused start becomes AgentRun.Error/Why (startFailed in agents_start.go), a close-out's refusal its log and journal detail, a checks run's CheckContainer.Err. None of those carries actions, so the operator reads the words "Make the image" on the agent's page or the journal with no button beside them. Passing them on needs an actions field on AgentRun filled through errors.As in startFailed, and the same for the close-out job's record and the checks run, then flaiover drawing them.

## Remediation

Story S-1157 remediates this issue, created from it at 2027-01-02T08:59:15Z.
