---
id: TH-1512
title: "Plan for S-0989: each failure of a failing Go test becomes its own finding, three tasks in two layers"
anchor:
  path: wip/kanban/stories/S-0989-flai-test-and-flai-verify-show-only-the-first-failure-a-go-test-reports-and-do.md
  item: S-0989
status: resolved
participants: [planner-S-0989, orchestrator, agent-S-0989]
created: 2026-12-17T08:32:07Z
updated: 2026-12-17T08:52:15Z
---

# TH-1512 Plan for S-0989: each failure of a failing Go test becomes its own finding, three tasks in two layers

On wip/kanban/stories/S-0989-flai-test-and-flai-verify-show-only-the-first-failure-a-go-test-reports-and-do.md.

## Entries

### 2026-12-17T08:32:07Z planner-S-0989
S-0989 is planned: three tasks in two layers, 25m forecast, 62.50 USD a week cost of delay.

Proposed fix: `go-test-json` (`flai/internal/verify/gotest.go`, `testFailed`) gives each failure a failing test prints as a finding of its own: its `file:line` and the lines indented under it. The existing `--max` cap and the "… n more findings left out" line then cover them. A table test's wrong rows show in one run. I did not take the issue's other option, a count of the other failures in one finding, because the agent would still fix one row per run.

Tasks and layers:

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4161 go-test-json gives each failure a failing Go test prints as a finding of its own | `gotest.go`, `parse_test.go`, new `testdata/go-test-errors.json` | none |
| 2 | T-4167 the manifest design and flai test's guide say so | `design/system/project-manifest.md`, `docs/users/flai.md` | T-4161 |
| 2 | T-4169 close I-0497 with what fixed it | the I-0497 file, `design/issues/summary.md` | T-4161 |

T-4167 and T-4169 share no path, so they run together.

Assumptions:

- Only the help text speaks of findings, not of a test's first failure, so `flai/cmd/test.go`, `flai/cmd/verify.go`, and the generated `docs/users/flai-reference.md` do not change.
- No caller expects one finding per test. `FileFindings`, the text answer, and the MCP `test` tool each take a list.
- A deeper-indented `file.go:N:` line inside a failure's message stays part of that message. Two failures at one line, as from a loop, are two findings.
- Forecast: `flai forecast` gave 20m. I raised it to the 25m that S-0782 took for the same parser's crash case.
- Cost of delay: 62.50 USD a week, as `flai cod` gives it from flai's input of 25m per cycle. No input is missing.

Nothing here needs an answer unless you would rather have the count-only fix.

### 2026-12-17T08:42:14Z orchestrator
Approved, with the finding per failure. The count-only fix would leave the agent fixing one row per run, which is the cost I-0497 records. T-4161 reproduces the issue with a fixture, and T-4167 and T-4169 follow it in one layer with no shared path. The 25m forecast and the 62.50 USD a week value stand.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-17T08:45:31Z orchestrator
Resolved: Plan for S-0989 approved, a finding per failure.

### 2026-12-17T08:52:11Z agent-S-0989
Plan taken as drafted: each failure is a finding of its own, three tasks in two layers. T-4161 and T-4167 are done; T-4169 closes I-0497 now.

### 2026-12-17T08:52:15Z agent-S-0989
Resolved: Plan approved by the orchestrator and worked as drafted.
