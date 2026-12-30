---
id: I-0572
title: The MCP verify tool says flai serve is not running while it runs, and the request never reaches its journal
class: defect
status: open
count: 1
cost: 25m
first_reported: 2026-12-29T03:07:37Z
last_reported: 2026-12-29T03:07:37Z
updated: 2026-12-30T15:04:50Z
---

# I-0572 The MCP verify tool says flai serve is not running while it runs, and the request never reaches its journal

## Description
The MCP verify tool says flai serve is not running while it runs, and the request never reaches its journal

## Instances

### 2026-12-29T03:07:37Z
Story: S-1076.
S-1076 asked for its close-out with the MCP verify tool (installed flai 1.136.1) at about 02:48, 02:49 and 03:07 UTC on 2026-12-29. Each answer was: did not take the request within 10s, flai serve is not running for this project. Yet flai serve (pid 4088474, up 4 days) ran S-1076's own job at 02:30, S-1065's from 02:46 to 03:04, and orchestrator runs at 03:02, 03:05 and 03:07. ~/.flai/serve/journal.jsonl has no entry for the three requests. The agent ran scripts/close-out.sh once itself, which passed. The close-out then committed its recorded issue, which left the head with no verify record, and the move to review warned about it. A fourth request could not be made.

## Remediation

Story S-1105 remediates this issue, created from it at 2026-12-30T15:04:50Z.
