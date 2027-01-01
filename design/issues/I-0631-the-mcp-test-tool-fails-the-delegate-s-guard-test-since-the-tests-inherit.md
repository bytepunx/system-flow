---
id: I-0631
title: The MCP test tool fails the delegate's guard test, since the tests inherit CLAUDE_PROJECT_DIR from the harness
class: efficiency
status: closed
count: 1
first_reported: 2027-01-01T08:49:24Z
last_reported: 2027-01-01T08:49:24Z
updated: 2027-01-01T12:09:14Z
---

# I-0631 The MCP test tool fails the delegate's guard test, since the tests inherit CLAUDE_PROJECT_DIR from the harness

## Description
The MCP test tool fails the delegate's guard test, since the tests inherit CLAUDE_PROJECT_DIR from the harness

## Instances

### 2027-01-01T08:49:24Z
Story: S-1135.
Calling the MCP tool test on S-1135 failed TestGuardHoldsTheDelegateToItsFile in flai/cmd/guard_roles_test.go, and flai test from the shell passed the same tree. The MCP server inherits CLAUDE_PROJECT_DIR from Claude Code, flai guard reads it for the delegate and the assistant (flai/cmd/guard.go, assistantsProject), and the test clears it for neither, so the guard read the main checkout in place of the scratch project. Run flai test from the shell until the test tool drops the variable or the tests clear it.

## Remediation
Closed 2027-01-01T12:09:14Z: TestGuardHoldsTheDelegateToItsFile clears CLAUDE_PROJECT_DIR, so the guard it runs reads the project the test made and not the session's own (S-1136)
