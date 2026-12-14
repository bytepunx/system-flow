---
id: I-0475
title: "A planner's cost of delay question on a story already in progress holds the finished story's acceptance: S-0940 waited 42,269 s in review for a figure that ordered nothing by then"
class: efficiency
status: closed
count: 1
cost: 11h44m
first_reported: 2026-12-14T06:10:56Z
last_reported: 2026-12-14T06:10:56Z
updated: 2026-12-14T21:46:51Z
usage:
  strategic:
    - kind: analyzer
      seconds: 97
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 6
          output: 5231
          cache_read: 623054
          cache_write: 28285
          cost: 0.7865
        - model: claude-haiku-5-5
          input: 33
          output: 12547
          cache_read: 2158055
          cache_write: 43062
          cost: 0.1387
---

# I-0475 A planner's cost of delay question on a story already in progress holds the finished story's acceptance: S-0940 waited 42,269 s in review for a figure that ordered nothing by then

## Description
A planner's cost of delay question on a story already in progress holds the finished story's acceptance: S-0940 waited 42,269 s in review for a figure that ordered nothing by then

## Instances

### 2026-12-14T06:10:56Z
Report: design/analysis/2026-12-14-all.md.
Analyzer run of 2026-12-14 (S-0959). The operator made S-0940 and it was pulled within 5 s; its planner then asked for a cost of delay input, which orders stories that wait. The story was in progress already, so the figure could order nothing, yet the open thread is the acceptance blocker thread_open (ADR-0093), and the story sat in review 11.7 h after 1.3 h of work. The same wait started six needless close-outs (the issue filed beside this one).

## Impact
flai stats items[] S-0940: queue_time_seconds 5, time_in_state_seconds in-progress 4,787 and review 42,269, started 2026-12-11T04:49:55Z, completed 17:54:11Z. TH-1445, "S-0940 needs a cost of delay input: recommend time lost 1h per cycle (150 USD a week)", opened by planner-S-0940 at 04:50:42Z, 47 s after the story started; the orchestrator's recommendation at 04:51:55Z, marked for the operator alone; the operator's answer at 17:53:32Z. wip/agents/orchestrator.md: "S-0940 stays in review: only your answer on TH-1445, its cost of delay figure, holds it." orchestration.release is policy threshold with count 1, so the story's value changes no release decision either.

- time_lost_per_cycle: 11h44m

## Remediation

Found by the analysis in [2026-12-14-all.md](../analysis/2026-12-14-all.md).

Story S-0962 remediates this issue, created from it at 2026-12-14T20:13:59Z.
Closed 2026-12-14T21:46:51Z: S-0962 removed the needless question at its source. flai cod on a story under way (in progress or in review) with no inputs and nothing to share from its epic now says it needs no cost of delay input, naming no flai edit flag (TestCostOfDelayRefusals, TestCodCommand reproduce it). The planner's role file asks for a cost of delay input only while the story is in the backlog or ready, reading its status first; the orchestrator's role file, under plan_backlog_stories, answers a planner's cost of delay question on a started story that the figure orders nothing and resolves the thread, setting nothing, where it used to escalate it and leave it open to hold acceptance. The strategic-agents convention and design say the same.
