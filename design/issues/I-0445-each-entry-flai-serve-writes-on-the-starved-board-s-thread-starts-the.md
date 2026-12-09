---
id: I-0445
title: Each entry flai serve writes on the starved board's thread starts the orchestrator, which leaves a flai serve notice alone and finds nothing to plan or promote
class: efficiency
status: closed
count: 1
cost: 1m
first_reported: 2026-12-07T06:09:42Z
last_reported: 2026-12-07T06:09:42Z
updated: 2026-12-09T05:57:21Z
usage:
  strategic:
    - kind: analyzer
      seconds: 126
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 21
          output: 12275
          cache_read: 2106469
          cache_write: 66189
          cost: 1.9715
        - model: claude-haiku-5-5
          input: 34
          output: 14650
          cache_read: 1748436
          cache_write: 62912
          cost: 0.1056
---

# I-0445 Each entry flai serve writes on the starved board's thread starts the orchestrator, which leaves a flai serve notice alone and finds nothing to plan or promote

## Description
Each entry flai serve writes on the starved board's thread starts the orchestrator, which leaves a flai serve notice alone and finds nothing to plan or promote

## Instances

### 2026-12-07T06:09:42Z
Report: design/analysis/2026-12-07-all.md.
Found by the analyzer's run of 2026-12-07. flai serve opens the starved board's thread only when no ready story can start and flai promote --candidates lists no candidate (ADR-0285), and adds an entry when its list changes, at most once every 15 minutes. Each entry makes the thread await the operator, which starts the orchestrator. design/conventions/strategic-agents.md tells the orchestrator to leave out threads "whose last entry is by neither a story's agent nor a planner, such as flai serve's notices", so the run can answer nothing, and the condition that opened the thread means it has nothing to plan or promote. Its first entry, 2026-12-02T20:31:11Z: "TH-1353 (board starved): no action. Last entry is flai serve's notice, so not mine to answer." Six of the thirteen entries on TH-1353 and TH-1361 name a story the operator had just made (S-0867, S-0868, S-0869, S-0870, S-0875, S-0877) as "no forecast duration; no cost of delay value", one in the second its creation was committed, and four more take such a story off again 15 minutes later.

## Impact
The serve journal holds eleven orchestrator starts between 2026-12-02T20:30:54Z and 2026-12-07T06:01:26Z whose one reason is "thread TH-1353 awaits the operator: The board is starved" or the same for TH-1361, each about 30 seconds after an entry of flai serve's on the thread. wip/agents/orchestrator.md holds 23 activity entries that name either thread, each saying no action was taken, at 0.04 to 0.26 USD each, estimated, of the 109 entries the orchestrator logged in that time (flai stats strategic[].log). 10m is eleven runs at under a minute each.

- time_lost_per_cycle: 10m

## Remediation

Found by the analysis in [2026-12-07-all.md](../analysis/2026-12-07-all.md).

Story S-0915 remediates this issue, created from it at 2026-12-09T00:06:25Z.
Closed 2026-12-09T05:57:21Z: S-0915 (ADR-0350): the awaits-orchestrator condition now holds for a thread awaiting the operator only when its newest entry is by a story's agent or a planner (roles.Occurrence.ByAgent, set in serve.occurrenceOf through threads.AgentAuthor), so an entry flai serve writes on the starved board's thread, or any other flai serve notice, starts no orchestrator run. TestAStarvedBoardThreadEntryOfI0445StartsNoOrchestrator reproduces it.
