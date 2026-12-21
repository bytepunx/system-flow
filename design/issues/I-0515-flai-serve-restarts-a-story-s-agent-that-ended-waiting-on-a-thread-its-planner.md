---
id: I-0515
title: flai serve restarts a story's agent that ended waiting on a thread its planner opened, since only the agent's own question counts as asked
class: defect
status: open
count: 1
cost: 3m
first_reported: 2026-12-21T08:36:00Z
last_reported: 2026-12-21T08:36:00Z
updated: 2026-12-21T08:36:00Z
---

# I-0515 flai serve restarts a story's agent that ended waiting on a thread its planner opened, since only the agent's own question counts as asked

## Description
flai serve restarts a story's agent that ended waiting on a thread its planner opened, since only the agent's own question counts as asked

## Instances

### 2026-12-21T08:36:00Z
Story: S-1026.
S-1026's last task waits on TH-1563, which planner-S-1026 opened and on which the orchestrator's recommendation awaits the operator. The story's agent wrote its narrative and ended with exit 0 at 2026-12-21T08:35:10Z. flai serve judged the run failed and started it again at 08:35:19Z, automatic restart 1 of 2, with nothing for it to do. Cause, read from the code and not reproduced in a test: awaitsAnswer in flai/internal/serve/agents_activity.go counts a thread only when its last entry is the agent's, or when the agent opened it and a recommendation is pending. A thread on the story that the planner opened and the operator has not answered is neither. Worked around by the agent adding its own recommendation to the thread, so that the last entry is its own. The inbox has the same gap: it says such a thread awaits the story's agent (awaiting you), though it awaits the operator's confirmation.

## Remediation
