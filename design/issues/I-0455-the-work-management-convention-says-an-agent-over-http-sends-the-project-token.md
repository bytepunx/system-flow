---
id: I-0455
title: The work-management convention says an agent over HTTP sends the project token and names itself in X-Flai-Agent, which since ADR-0348 holds only for a session started by hand
class: defect
status: closed
count: 1
cost: 5m
first_reported: 2026-12-09T03:36:58Z
last_reported: 2026-12-09T03:36:58Z
updated: 2026-12-11T06:10:43Z
---

# I-0455 The work-management convention says an agent over HTTP sends the project token and names itself in X-Flai-Agent, which since ADR-0348 holds only for a session started by hand

## Description
The work-management convention says an agent over HTTP sends the project token and names itself in X-Flai-Agent, which since ADR-0348 holds only for a session started by hand

## Instances

### 2026-12-09T03:36:58Z
Story: S-0897.
S-0897 (ADR-0348) has flai serve hand each HTTP run a credential of its own, which names the run whatever X-Flai-Agent says. design/conventions/work-management.md § Rules (second bullet) and its template copy template/root/design/conventions/work-management.md still say an agent that cannot start a process reaches the server "with the token flai mcp token prints as a bearer and its name in the X-Flai-Agent header". That is true only of a session started by hand. S-0897 left the baseline alone: a baseline rule changes in template/ first, through a story of its own.

## Remediation

Story S-0937 remediates this issue, created from it at 2026-12-11T04:44:28Z.
Closed 2026-12-11T06:10:43Z: S-0937 rewrote the second bullet of ## Rules in the work-management convention and its template copy: a run flai serve starts reaches the HTTP MCP server with the credential of its run and is named by its run, and only a session started by hand sends the project token and names itself in X-Flai-Agent (ADR-0348)
