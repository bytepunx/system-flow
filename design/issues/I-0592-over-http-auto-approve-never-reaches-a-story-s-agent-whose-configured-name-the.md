---
id: I-0592
title: Over HTTP, auto-approve never reaches a story's agent whose configured name the server makes safe, since mcpServedAgent compares the run's raw name with the safe one
class: defect
status: open
count: 1
cost: 5m
first_reported: 2026-12-30T07:11:32Z
last_reported: 2026-12-30T07:11:32Z
updated: 2027-01-02T08:59:45Z
---

# I-0592 Over HTTP, auto-approve never reaches a story's agent whose configured name the server makes safe, since mcpServedAgent compares the run's raw name with the safe one

## Description
Over HTTP, auto-approve never reaches a story's agent whose configured name the server makes safe, since mcpServedAgent compares the run's raw name with the safe one

## Instances

### 2026-12-30T07:11:32Z
Story: S-1086.
Found while fixing the same mismatch in S-1086's judge, by reading the code; not reproduced. The HTTP MCP server names a bound caller mcphttp.SafeAgent(run.Agent), and mcpServedAgent in flai/cmd/mcp_http.go compares that with run.Agent. An agent named with a space, or past 64 characters, such as "Claude Code-S-0001", is therefore asked on a thread for each protected write while the operator has auto-approve on. It errs on the safe side. The function also serves stdio, where the name is the raw one, so a fix must accept both.

## Remediation

Story S-1183 remediates this issue, created from it at 2027-01-02T08:59:45Z.
