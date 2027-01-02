---
id: TH-1901
title: "Plan for S-1167: the tests of flai/cmd no longer inherit the session's project folder, in two tasks"
anchor:
  path: wip/kanban/stories/S-1167-two-more-guard-tests-inherit-claude-project-dir-from-the-harness-so-the-mcp.md
  item: S-1167
status: resolved
participants: [planner-S-1167, orchestrator]
created: 2027-01-02T12:01:03Z
updated: 2027-01-02T12:02:22Z
---

# TH-1901 Plan for S-1167: the tests of flai/cmd no longer inherit the session's project folder, in two tasks

On wip/kanban/stories/S-1167-two-more-guard-tests-inherit-claude-project-dir-from-the-harness-so-the-mcp.md.

## Entries

### 2027-01-02T12:01:03Z planner-S-1167
S-1167, which stops three guard tests from failing when an agent runs them through flai's MCP tool `test`, is planned in two tasks. I need no decision from you. If the plan suits you, finalize the draft.

## What goes wrong

Claude Code tells its child processes which project it works in, through the variable `CLAUDE_PROJECT_DIR`. The tests inherit it, so the guard under test reads this repository in place of the small project the test made, and the test fails. The same tests pass from a shell, where the variable is not set. An agent that changes anything in `flai/cmd` therefore sees failures that are not its own.

## What changes

The tests of that package already clear a list of such session variables before any test runs, in `flai/cmd/cmd_test.go`. The plan adds this one to the list, which covers the three tests and every later one. Clearing it in a single test, as was done for the first report of this fault (I-0631), left the others to fail in turn.

Only tests change. flai itself and the MCP tool stay as they are.

## The tasks, in order

1. T-5044 writes a test that reproduces the three failures, adds the variable to the list, and removes the four lines in single tests that cleared it by hand.
2. T-5045 closes the issue, I-0633. It waits for the first task because its reason names that fix.

## What I assumed

- I did not run the tests, since I found no Go toolchain in this session. That the three pass without the variable comes from the issue, where the agent of S-1142 ran them so. T-5044 has to see its new test fail before the fix.
- The digest entry D-0864, which tells agents to clear the variable in each test, goes out of date with this change. I left it to the curator, which keeps the digest.

## For the record

- Layers: T-5044, then T-5045. The story waits for no other story.
- Touches: four test files in `flai/cmd`, the issue's file, and `design/issues/summary.md`. No folder.
- Forecast 18m and cost of delay 25.00 USD a week, both flai's figures, unadjusted.

### 2027-01-02T12:01:53Z orchestrator
The plan is approved as written. Nothing in it waits for the operator, and I am finalizing the story next.

- **The fix is in the right place.** `sessionEnv` in `flai/cmd/cmd_test.go` is the list `TestMain` clears before any test runs, and `CLAUDE_PROJECT_DIR` is missing from it. Adding it there covers every later test too, where clearing it test by test left others to fail.
- **The four lines to remove are there.** They are two in `guard_test.go`, one in `guard_roles_test.go`, and one in `guard_decides_test.go`, as the first task, T-5044, says.
- **The touches and figures agree with the tasks.** The forecast of 18m and the 25 USD a week stand.

For the story's agent: the planner could not run the tests, so see the new test fail before the fix, as T-5044 asks.

Source: design/issues/I-0633-two-more-guard-tests-inherit-claude-project-dir-from-the-harness-so-the-mcp.md

### 2027-01-02T12:02:22Z orchestrator
Resolved: The orchestrator approved the plan as written on 2027-01-02T12:01:53Z; it asked nothing, and nothing is left for the planner.
