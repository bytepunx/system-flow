---
id: I-0633
title: Two more guard tests inherit CLAUDE_PROJECT_DIR from the harness, so the MCP test tool fails them
class: efficiency
status: open
count: 1
first_reported: 2027-01-01T13:50:35Z
last_reported: 2027-01-01T13:50:35Z
updated: 2027-01-01T13:50:35Z
---

# I-0633 Two more guard tests inherit CLAUDE_PROJECT_DIR from the harness, so the MCP test tool fails them

## Description
Two more guard tests inherit CLAUDE_PROJECT_DIR from the harness, so the MCP test tool fails them

## Instances

### 2027-01-01T13:50:35Z
Story: S-1138.
Story: S-1138. TestGuardLetsTheDelegateRunFlaiByTheProjectsScript and TestGuardHoldsTheDelegateToTheMainCheckoutsFile in flai/cmd/guard_roles_test.go do not clear CLAUDE_PROJECT_DIR, as I-0631 had TestGuardHoldsTheDelegateToItsFile do, so the MCP tool test fails flai/cmd for every story that touches it, and flai test from the shell passes.

## Remediation
