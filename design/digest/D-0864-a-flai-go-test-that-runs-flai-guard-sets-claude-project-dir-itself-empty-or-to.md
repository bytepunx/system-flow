---
id: D-0864
title: A flai Go test that runs flai guard sets CLAUDE_PROJECT_DIR itself, empty or to the test's project, since the MCP test tool's run inherits it from Claude Code and the guard would read the main checkout instead
kind: cause
sources: [I-0631, S-1135, S-1136, S-1138, I-0633]
topics: [testing, guard, flai, go, mcp, code]
paths: [flai/cmd/guard_roles_test.go, flai/cmd/guard_decides_test.go, flai/cmd/guard_test.go, flai/cmd/guard.go]
date: 2027-01-01
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0864 A flai Go test that runs flai guard sets CLAUDE_PROJECT_DIR itself, empty or to the test's project, since the MCP test tool's run inherits it from Claude Code and the guard would read the main checkout instead

`TestGuardHoldsTheDelegateToItsFile` in `flai/cmd/guard_roles_test.go` failed when S-1135's agent called the MCP tool `test`. `flai test` from the shell passed on the same tree.

From I-0631:

> The MCP server inherits CLAUDE_PROJECT_DIR from Claude Code, flai guard reads it for the delegate and the assistant (flai/cmd/guard.go, assistantsProject), and the test clears it for neither, so the guard read the main checkout in place of the scratch project.

S-1136 fixed it in the test, with `t.Setenv("CLAUDE_PROJECT_DIR", "")` as its first line. `TestGuardKeepsDecidingToTheDelegateAndConfirmingToTheOperator` in `guard_decides_test.go`, which the story added, starts the same way. The tool still passes the variable on.

S-1138 found two more tests in `guard_roles_test.go` with the same fault: `TestGuardLetsTheDelegateRunFlaiByTheProjectsScript` and `TestGuardHoldsTheDelegateToTheMainCheckoutsFile`. It recorded them as I-0633 and did not fix them. While I-0633 is open, the MCP tool `test` fails `flai/cmd` on these two for every story that touches that package, and `flai test` from the shell passes. So a failure of these two alone through the tool is not the story's own.

So a new test that runs `flai guard` sets the variable before anything else: empty, or the test's own project when the test is about it. When a guard test fails through the tool and passes from the shell, look for this first.

Sources: I-0631, S-1135, S-1136, S-1138, I-0633.
