---
id: D-0864
title: A flai Go test that runs flai guard sets CLAUDE_PROJECT_DIR itself, empty or to the test's project, since the MCP test tool's run inherits it from Claude Code and the guard would read the main checkout instead
kind: cause
sources: [I-0631, S-1135, S-1136, S-1138, I-0633, S-1142]
topics: [testing, guard, flai, go, mcp, code]
paths: [flai/cmd/guard_roles_test.go, flai/cmd/guard_decides_test.go, flai/cmd/guard_test.go, flai/cmd/mcp_judge_test.go, flai/cmd/guard.go]
date: 2027-01-01
status: active
absorbed_by: ""
asked_again: []
cited: [S-1167, T-5045, TH-1901]
---

# D-0864 A flai Go test that runs flai guard sets CLAUDE_PROJECT_DIR itself, empty or to the test's project, since the MCP test tool's run inherits it from Claude Code and the guard would read the main checkout instead

`TestGuardHoldsTheDelegateToItsFile` in `flai/cmd/guard_roles_test.go` failed when S-1135's agent called the MCP tool `test`. `flai test` from the shell passed on the same tree.

From I-0631:

> The MCP server inherits CLAUDE_PROJECT_DIR from Claude Code, flai guard reads it for the delegate and the assistant (flai/cmd/guard.go, assistantsProject), and the test clears it for neither, so the guard read the main checkout in place of the scratch project.

S-1136 fixed it in the test, with `t.Setenv("CLAUDE_PROJECT_DIR", "")` as its first line. `TestGuardKeepsDecidingToTheDelegateAndConfirmingToTheOperator` in `guard_decides_test.go`, which the story added, starts the same way. The tool still passes the variable on.

Three more tests have the same fault, and I-0633 records them, still open when this was written:

- `TestGuardLetsTheDelegateRunFlaiByTheProjectsScript` in `guard_roles_test.go`, found by S-1138
- `TestGuardHoldsTheDelegateToTheMainCheckoutsFile` in `guard_roles_test.go`, found by S-1138
- `TestMCPOverHTTPHoldsTheDelegateAsTheHookDoes` in `mcp_judge_test.go`, found by S-1142. It tests the HTTP MCP server beside the guard, so the fault is not in the guard's own test files alone.

While I-0633 is open, the MCP tool `test` fails `flai/cmd` on these three for every story that touches that package. A failure of these alone through the tool is not the story's own. S-1142 showed it by running the tier from the shell without the variable, where all three pass:

```text
env -u CLAUDE_PROJECT_DIR scripts/flai.sh test
```

So a new test that runs `flai guard`, or judges a call as it does, sets the variable before anything else: empty, or the test's own project when the test is about it. When such a test fails through the tool and passes from the shell, look for this first.

Sources: I-0631, S-1135, S-1136, S-1138, I-0633, S-1142.
