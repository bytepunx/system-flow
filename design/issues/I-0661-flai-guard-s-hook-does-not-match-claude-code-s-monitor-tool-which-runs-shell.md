---
id: I-0661
title: flai guard's hook does not match Claude Code's Monitor tool, which runs shell commands, so a sub-agent may run there what the guard refuses it in Bash
class: defect
status: open
count: 1
first_reported: 2027-01-02T11:31:09Z
last_reported: 2027-01-02T11:31:09Z
updated: 2027-01-02T11:31:09Z
---

# I-0661 flai guard's hook does not match Claude Code's Monitor tool, which runs shell commands, so a sub-agent may run there what the guard refuses it in Bash

## Description
flai guard's hook does not match Claude Code's Monitor tool, which runs shell commands, so a sub-agent may run there what the guard refuses it in Bash

## Instances

### 2027-01-02T11:31:09Z
Found by planner-S-1161 while planning S-1161 (TH-1894), by reading the code; not reproduced. The PreToolUse hook in .claude/settings.json that runs flai guard matches Bash, the flai MCP tools, and the file-editing tools, and flai/internal/guard/claudecode.go reads a command line from Bash alone. A session or sub-agent that has Monitor could run a command there unjudged. Try it first, then match Monitor in the hook and read its command as Bash's.

## Remediation
