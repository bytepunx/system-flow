---
id: I-0590
title: On the host a role can read the project's MCP token with its harness's Read tool, which no hook sees, and be served over HTTP as the operator's own session, unjudged
class: defect
status: open
count: 1
cost: 10m
first_reported: 2026-12-30T06:40:19Z
last_reported: 2026-12-30T06:40:19Z
updated: 2027-01-02T08:59:20Z
---

# I-0590 On the host a role can read the project's MCP token with its harness's Read tool, which no hook sees, and be served over HTTP as the operator's own session, unjudged

## Description
On the host a role can read the project's MCP token with its harness's Read tool, which no hook sees, and be served over HTTP as the operator's own session, unjudged

## Instances

### 2026-12-30T06:40:19Z
Story: S-1086.
Found while working S-1086, by reading the code; not reproduced. ADR-0413 judges each tool call of a run's own credential, and mounts /dev/null over .flai-cache/mcp.token in a strategic agent's container. A role that runs on the host has no such mount. flai guard refuses a shell line that names the file, but the hook matches Bash, the flai MCP tools, and the file-editing tools, not Read, so a role can read the token with Read and send it as a literal bearer with curl. The server serves that caller unbound and unjudged, since it is how the operator's own session calls (ADR-0348 section 4). Possible ways to close it: hook Read, Grep, and Glob for that path, or deny the path in each harness's permission rules.

## Remediation

Story S-1161 remediates this issue, created from it at 2027-01-02T08:59:20Z.
