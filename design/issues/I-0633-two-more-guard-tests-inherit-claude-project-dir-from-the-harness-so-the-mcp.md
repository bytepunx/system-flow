---
id: I-0633
title: Two more guard tests inherit CLAUDE_PROJECT_DIR from the harness, so the MCP test tool fails them
class: efficiency
status: open
count: 2
cost: 5m
first_reported: 2027-01-01T13:50:35Z
last_reported: 2027-01-01T18:58:41Z
updated: 2027-01-02T08:59:27Z
---

# I-0633 Two more guard tests inherit CLAUDE_PROJECT_DIR from the harness, so the MCP test tool fails them

## Description
Two more guard tests inherit CLAUDE_PROJECT_DIR from the harness, so the MCP test tool fails them

## Instances

### 2027-01-01T13:50:35Z
Story: S-1138.
Story: S-1138. TestGuardLetsTheDelegateRunFlaiByTheProjectsScript and TestGuardHoldsTheDelegateToTheMainCheckoutsFile in flai/cmd/guard_roles_test.go do not clear CLAUDE_PROJECT_DIR, as I-0631 had TestGuardHoldsTheDelegateToItsFile do, so the MCP tool test fails flai/cmd for every story that touches it, and flai test from the shell passes.

### 2027-01-01T18:58:41Z
Story: S-1142.
S-1142, T-4942: the MCP tool test failed TestGuardLetsTheDelegateRunFlaiByTheProjectsScript, TestGuardHoldsTheDelegateToTheMainCheckoutsFile, and TestMCPOverHTTPHoldsTheDelegateAsTheHookDoes, which a change of flai/cmd selects. All three pass with `env -u CLAUDE_PROJECT_DIR scripts/flai.sh test`.

## Remediation

Story S-1167 remediates this issue, created from it at 2027-01-02T08:59:27Z.
