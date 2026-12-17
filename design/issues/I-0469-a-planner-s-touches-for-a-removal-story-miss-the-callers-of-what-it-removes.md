---
id: I-0469
title: A planner's touches for a removal story miss the callers of what it removes
class: efficiency
status: closed
count: 1
cost: 40m
first_reported: 2026-12-12T04:24:33Z
last_reported: 2026-12-12T04:24:33Z
updated: 2026-12-17T11:40:33Z
---

# I-0469 A planner's touches for a removal story miss the callers of what it removes

## Description
A planner's touches for a removal story miss the callers of what it removes

## Instances

### 2026-12-12T04:24:33Z
Story: S-0945.
S-0945 was planned with 37 touches and a 1h forecast, on the reasoning that removing code is quicker than writing it. It changed about 95 files across 7 tasks: the callers of the removed providers map, agent provider key, and command were in guard, mcpserver, hostapi writes, cmd, the dashboard's item forms, and four design documents the planner had not listed. An explorer pass and widened touches made the plan sequential, and the story took about 3h of agent time.

## Remediation

Story S-0988 remediates this issue, created from it at 2026-12-17T08:26:30Z.
Closed 2026-12-17T11:40:33Z: S-0988: flai touches suggest --refs <name> lists every tracked file that names what a story removes or renames, outside the folders flai writes, which co-change missed in S-0945; the planner's role file and strategic-agents.md tell it to run it on each such name, keep every file it lists among the touches or say why under ### Planning, and size the forecast from those touches.
