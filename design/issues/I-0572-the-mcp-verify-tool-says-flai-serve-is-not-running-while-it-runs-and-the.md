---
id: I-0572
title: The MCP verify tool says flai serve is not running while it runs, and the request never reaches its journal
class: defect
status: open
count: 2
cost: 13m
first_reported: 2026-12-29T03:07:37Z
last_reported: 2026-12-30T16:46:11Z
updated: 2026-12-30T16:46:11Z
---

# I-0572 The MCP verify tool says flai serve is not running while it runs, and the request never reaches its journal

## Description
The MCP verify tool says flai serve is not running while it runs, and the request never reaches its journal

## Instances

### 2026-12-29T03:07:37Z
Story: S-1076.
S-1076 asked for its close-out with the MCP verify tool (installed flai 1.136.1) at about 02:48, 02:49 and 03:07 UTC on 2026-12-29. Each answer was: did not take the request within 10s, flai serve is not running for this project. Yet flai serve (pid 4088474, up 4 days) ran S-1076's own job at 02:30, S-1065's from 02:46 to 03:04, and orchestrator runs at 03:02, 03:05 and 03:07. ~/.flai/serve/journal.jsonl has no entry for the three requests. The agent ran scripts/close-out.sh once itself, which passed. The close-out then committed its recorded issue, which left the head with no verify record, and the move to review warned about it. A fourth request could not be made.

### 2026-12-30T16:46:11Z
Story: S-1112.
S-1112 asked for its close-out at 291c7d862 with the MCP tool verify while flai serve ran (up about 15 minutes, load average about 18), and was told after 10 s that flai serve is not running for this project.

## Remediation

Story S-1105 remediates this issue, created from it at 2026-12-30T15:04:50Z.
