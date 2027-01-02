---
id: I-0656
title: A cost of delay input set on an epic leaves its planned stories without a value, and nothing restarts their planner
class: efficiency
status: open
count: 1
cost: 10m
first_reported: 2027-01-02T09:29:05Z
last_reported: 2027-01-02T09:29:05Z
updated: 2027-01-02T09:29:05Z
---

# I-0656 A cost of delay input set on an epic leaves its planned stories without a value, and nothing restarts their planner

## Description
A cost of delay input set on an epic leaves its planned stories without a value, and nothing restarts their planner

## Instances

### 2027-01-02T09:29:05Z
TH-1862. The orchestrator set 1h30m a week on E-0047, the epic on prose a cold reader can follow, after the decision on TH-1798. Only S-1114, whose planner opened TH-1798, got its share. The epic's other drafts, S-1115 and S-1116, stayed without a value: `planHeld` in `flai/internal/serve/plancandidates.go` counts a change of a story for its epic, but not a change of the epic's input for a story, so `flai plan --candidates` left both out. The orchestrator then asked the operator to start the planner. A reply on each story's own plan thread, TH-1799 and TH-1800, starts it, but the orchestrator did not use that route. What would stop the question: make a backlog story that lacks only a cost of delay value a planning candidate again when its epic's input is newer than its last planner run, or have flai write the share itself. Until then, a line in the orchestrator's role or convention that names the reply on the plan thread would do.

## Remediation
