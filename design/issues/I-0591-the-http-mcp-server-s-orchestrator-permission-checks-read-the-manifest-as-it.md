---
id: I-0591
title: The HTTP MCP server's orchestrator permission checks read the manifest as it was when the server started, so a permission the operator turns on later is refused by the tool until the server restarts
class: defect
status: open
count: 1
cost: 10m
first_reported: 2026-12-30T06:40:22Z
last_reported: 2026-12-30T06:40:22Z
updated: 2027-01-02T08:59:21Z
---

# I-0591 The HTTP MCP server's orchestrator permission checks read the manifest as it was when the server started, so a permission the operator turns on later is refused by the tool until the server restarts

## Description
The HTTP MCP server's orchestrator permission checks read the manifest as it was when the server started, so a permission the operator turns on later is refused by the tool until the server restarts

## Instances

### 2026-12-30T06:40:22Z
Story: S-1086.
Met in S-1086 while testing the HTTP server's judge. flai guard and the judge of ADR-0413 read orchestration.permissions from system-flow.yaml at each call, but the tools' own checks (Repo.OrchestratorPermits) use the project as flai mcp http opened it at start. With a permission turned on after the start, the judge lets the call through and the tool then refuses it. The error is on the safe side: a permission turned off is refused by the judge at the next call.

## Remediation

Story S-1162 remediates this issue, created from it at 2027-01-02T08:59:21Z.
