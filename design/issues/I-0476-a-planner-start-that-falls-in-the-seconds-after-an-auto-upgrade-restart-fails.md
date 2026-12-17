---
id: I-0476
title: A planner start that falls in the seconds after an auto-upgrade restart fails because the project's HTTP MCP server is not up yet, and is not tried again for an hour or more
class: defect
status: open
count: 1
cost: 1h
first_reported: 2026-12-14T06:11:01Z
last_reported: 2026-12-14T06:11:01Z
updated: 2026-12-17T08:26:29Z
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

# I-0476 A planner start that falls in the seconds after an auto-upgrade restart fails because the project's HTTP MCP server is not up yet, and is not tried again for an hour or more

## Description
A planner start that falls in the seconds after an auto-upgrade restart fails because the project's HTTP MCP server is not up yet, and is not tried again for an hour or more

## Instances

### 2026-12-14T06:11:01Z
Report: design/analysis/2026-12-14-all.md.
Analyzer run of 2026-12-14 (S-0959). Two of the week's three failed planner starts came 12 s and 16 s after flai host restarted flai serve for an upgrade, before it had started the project's HTTP MCP server, which a container harness needs. The start was refused rather than held until the server answered, and the story's plan came 1 h and 2 h 37 m later. With a release per accepted story the restart window opens dozens of times a week.

## Impact
Serve journal: auto-upgrade done 2026-12-09T02:25:53Z ("installed it and restarts"), then plan failed at 02:26:09Z, "the planner for S-0901 could not be started: harness container reaches flai's MCP server over HTTP, and the project's is not running"; S-0901's planner next started at 05:03:18Z, on the operator's ask. Auto-upgrade done 2026-12-11T18:10:59Z, then plan failed at 18:11:11Z with the same words for S-0941; its planner started at 19:11:19Z. 56 auto-upgrades were done in the week.

- time_lost_per_cycle: 1h

## Remediation

Found by the analysis in [2026-12-14-all.md](../analysis/2026-12-14-all.md).

Story S-0987 remediates this issue, created from it at 2026-12-17T08:26:29Z.
