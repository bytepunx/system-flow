---
id: I-0471
title: The MCP server's flai falls behind a fresh flai publish again, so its test and task_done tools refuse the story's manifest
class: efficiency
status: open
count: 1
cost: 10m
first_reported: 2026-12-12T23:18:52Z
last_reported: 2026-12-12T23:18:52Z
updated: 2026-12-12T23:18:52Z
---

# I-0471 The MCP server's flai falls behind a fresh flai publish again, so its test and task_done tools refuse the story's manifest

## Description
The MCP server's flai falls behind a fresh flai publish again, so its test and task_done tools refuse the story's manifest

## Instances

### 2026-12-12T23:18:52Z
Story: S-0949.
After the sync brought flai 1.120.0's publish onto story/S-0949, the MCP server's flai 1.119.0 refused the worktree's system-flow.yaml (needs flai 1.120.0 or newer) for the test and task_done tools, so the story's agent ran scripts/flai.sh test and scripts/flai.sh task done from the tree. I-0157 recorded the same and is closed.

## Remediation
