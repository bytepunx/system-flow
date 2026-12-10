---
id: T-3837
type: task
nature: improvement
title: Reproduce I-0393 through flai formula run, and quote the input values role_run names
status: done
parent: S-0904
owner: alex
created: 2026-12-09T05:05:41Z
updated: 2026-12-10T01:25:00Z
transitions:
  - to: ready
    at: 2026-12-10T01:15:44Z
    by: agent-S-0904
  - to: in-progress
    at: 2026-12-10T01:15:44Z
    by: agent-S-0904
  - to: done
    at: 2026-12-10T01:25:00Z
    by: agent-S-0904
stream: S-0904
tags: [flai, security]
touches: [flai/cmd/formula_test.go, flai/internal/mcpserver/role.go, flai/internal/mcpserver/role_test.go]
after: [T-3836]
usage:
  source: log
  seconds: 556
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 52
      output: 15095
      cache_read: 2833909
      cache_write: 163020
      cost: 1.8698
---
# T-3837 Reproduce I-0393 through flai formula run, and quote the input values role_run names

## Work

This task proves T-3836's fix where the agent meets it, and closes the second place I-0393 names.

- In `flai/cmd/formula_test.go`, run `flai formula run` on a test formula whose `flai` and `script` steps use an input in their run lines. Give values holding `; touch pwned`, `$(id)`, a backtick, and a quote. Check that each step task's `## Work` and `## Done when` show the run with the value as one quoted shell word, inside a code span that still renders. Check that a value with a newline is refused before anything is written.
- `flai/internal/mcpserver/role.go` builds the `flai role run ... --input name=value` line it shows when it cannot start a role, with the value as given. Quote the value with T-3836's exported quoting, so that the line it names can be pasted into a shell as it is. Cover it in `role_test.go`.

This task waits for T-3836, whose run-line fill and exported quoting it tests and calls.

## Done when

- `formula_test.go` shows that `flai formula run` writes each hostile value into a step task's run line as one quoted shell word, and refuses a newline in a run-line input. The test failed before T-3836.
- `role_run`'s refusal line quotes each input value that is not safe bare, with a test.
- `scripts/flai-test.sh` passes for `flai/cmd` and `flai/internal/mcpserver`.

## Notes

Drafted by the planner. `flai/cmd/formula.go` is not in the touches: `formulaTaskSections` already takes the filled steps and picks a longer code-span fence when a run holds a backtick. If the test shows otherwise, change it, and `flai task done` widens the touches.
