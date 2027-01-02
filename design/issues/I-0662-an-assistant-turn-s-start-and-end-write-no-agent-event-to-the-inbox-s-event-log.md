---
id: I-0662
title: An assistant turn's start and end write no agent event to the inbox's event log, though the design says they do
class: defect
status: open
count: 1
cost: 10m
first_reported: 2027-01-02T11:52:18Z
last_reported: 2027-01-02T11:52:18Z
updated: 2027-01-02T11:52:18Z
---

# I-0662 An assistant turn's start and end write no agent event to the inbox's event log, though the design says they do

## Description
An assistant turn's start and end write no agent event to the inbox's event log, though the design says they do

## Instances

### 2027-01-02T11:52:18Z
Story: S-1148.
The paragraph on the turn's record in design/system/strategic-agents.md says flai serve appends the inbox's `agent` event on `assistant` as a turn starts and ends. No code under `flai/internal/serve/assistant*.go` calls `appendAgentEvent` or `appendAgentEnd`, which every other role's run does. `runConcerns` names the assistant for an event that is never written. The dashboard is told by its own notification, so only readers of `inbox` and `wait_for_events` miss a turn. S-1148 found it while testing what a cut turn says.

## Remediation
