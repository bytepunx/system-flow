---
id: S-1109
type: story
nature: improvement
title: An older flai refuses to open a project whose board names a rule a newer flai added, so a story cannot add a new rule to this repository's own board
status: in-progress
owner: alex
created: 2026-12-30T15:05:13Z
updated: 2026-12-31T08:52:52Z
transitions:
  - to: ready
    at: 2026-12-31T04:42:56Z
    by: alex
  - to: in-progress
    at: 2026-12-31T08:52:50Z
    by: agent-S-1109
blocked:
  - from: 2026-12-31T08:52:52Z
    reason: awaiting the operator on TH-1790
tags: [cli]
topics: [workflow, adr, release]
touches: [design/adrs/README.md, flai/internal/workflow/workflow.go, flai/internal/workflow/rules.go, flai/internal/workflow/validate.go, flai/internal/workflow/load.go, flai/internal/workflow/workflow_test.go, flai/internal/workflow/rules_test.go, flai/internal/workflow/load_test.go, flai/internal/workflow/baseline_test.go, flai/internal/check/check_workflow.go, flai/internal/check/workflow_test.go, flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/workitem/repo.go, flai/internal/workitem/repo_flow_test.go, flai/internal/mcpserver/server_test.go, flai/internal/workflow/fields.go, flai/internal/workflow/fields_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/workitem/fields_test.go, design/system/workflow.md, design/system/flai-cli.md, design/system/work-hierarchy.md, docs/users/flai.md, docs/operators/runbooks/change-the-board.md, design/issues/I-0518-an-older-flai-refuses-to-open-a-project-whose-board-names-a-rule-a-newer-flai.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 41
  priced_by: harness
  turns:
    - day: 2026-12-31
      work: 6
  models:
    - model: claude-opus-5-6
      input: 16
      output: 3311
      cache_read: 648993
      cache_write: 158852
      cost: 1.4669
  strategic:
    - kind: planner
      seconds: 240
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 36
          output: 26400
          cache_read: 3211040
          cache_write: 242934
          cost: 3.1138
    - kind: orchestrator
      seconds: 81
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 4
          output: 16
          cache_read: 208653
          cache_write: 20060
          cost: 0.2908
cost_of_delay:
  inputs:
    time_lost_per_cycle: 18m
    by: flai
    at: 2026-12-30T15:05:13Z
  value: 45
  by: planner-S-1109
  at: 2026-12-30T15:33:00Z
forecast:
  duration: 1h15m
  delivery: 2026-12-31T11:50:00Z
  basis: "Its own forecast of 1h15m; 1st in the pull order with an in-progress limit of 1, behind S-1104."
  by: flai
  at: 2026-12-31T08:09:55Z
finalized:
  by: alex
  at: 2026-12-31T04:42:52Z
---
# S-1109 An older flai refuses to open a project whose board names a rule a newer flai added, so a story cannot add a new rule to this repository's own board

## Goal

This story remediates [I-0518](../../../design/issues/I-0518-an-older-flai-refuses-to-open-a-project-whose-board-names-a-rule-a-newer-flai.md), "An older flai refuses to open a project whose board names a rule a newer flai added, so a story cannot add a new rule to this repository's own board". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0518 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0518 is closed with `flai issue close I-0518 --reason` saying what fixed it

## Tasks
- T-4776 A workflow file that names a rule flai does not implement is run without that rule, by an ADR, and flai check still reports it as an error
- T-4777 Each move that skips a rule flai lacks warns and names it, and flai logs the board's unknown rules once per process
- T-4778 The fields file lists the workflow rules flai implements, so the publish that adds one raises flai.minimum
- T-4779 The design and the guides say how a board's unknown rule is read and how a story adds a rule to this repository's board, and I-0518 is closed

## Notes

Cost of delay inputs set by flai from I-0518. time_lost_per_cycle 18m: 20m per occurrence × 1 occurrence ÷ 1.1 cycles of 168h (first reported 2026-12-22T13:57:55Z, 8 days before this story).

### Planning

Planned by planner-S-1109 on 2026-12-30. The plan is summarised in TH-1790, which asks for the solution to be confirmed before T-4776 is built.

The cause, read in the code: the parser in `flai/internal/workflow/workflow.go` refuses a file that names a rule outside `Vocabulary`, and `workitem.Open` refuses the project with it, as ADR-0307 §2 decides.

The proposed solution: flai runs the board without the rule it lacks. Each move that skips it warns, `flai check` still reports it as an error, and the publish that adds a rule raises `flai.minimum`, which ends the skip.

The story waits for no other. S-1097, in review, has the validating lane check a story with its branch's own flai. A story that adds a rule and names it on this board needs that to land too, but this story reads nothing S-1097 writes. S-1099 does the like for a work item's fields, in other files.

Touches, where each came from. The story declared none, and none is a folder.

| Touches | Source |
|---------|--------|
| `workflow.go`, `rules.go`, `validate.go`, and `load.go` in `flai/internal/workflow` | Layout: the parser, the vocabulary, the findings, and the load that refuses |
| `workflow_test.go`, `rules_test.go`, `load_test.go`, and `baseline_test.go` there | Layout and references: `rules_test.go` asserts the refusal, and `baseline_test.go` reads the template's board |
| `flai/internal/check/check_workflow.go` and `workflow_test.go` | References and co-change 14%: they report `workflow.rule` |
| `flai/internal/workitem/rules.go`, `repo.go`, `rules_test.go`, and `repo_flow_test.go` | Layout and co-change 39% and 9%: the move and the open |
| `flai/internal/mcpserver/server_test.go` | Goal: the issue met the refusal in an MCP call. Co-change 7% |
| `flai/internal/workflow/fields.go`, `flai/internal/workitem/front-matter-fields.txt`, and their tests | Design: work-hierarchy.md, on what raises `flai.minimum`. Co-change 7% to 9% |
| `design/system/workflow.md`, `flai-cli.md`, `work-hierarchy.md`, `docs/users/flai.md`, and `docs/operators/runbooks/change-the-board.md` | Design and co-change 5% to 14%: each says what an unknown rule or key does |
| `design/adrs/README.md` | Layout: the new ADR's index row. The ADR's own file has no number yet |
| I-0518's file and `design/issues/summary.md` | Criterion 2: closing an issue writes both |

Left out, with why:

- `flai/internal/mcpserver/server.go`, `flai/cmd/move.go`, and `flai/cmd/project.go`, co-change 9% to 27%: they pass on a move's warnings and an open's refusal as they are.
- `flai/internal/serve/flow.go`: it logs a refused open, and this board is no longer refused.
- `flai/internal/release/release.go`: it compares the fields file whole.
- `docs/users/flai-reference.md`, co-change 11%: no command or flag changes.
- `design/workflows/board.md`: naming `rebased` on it, which S-1027 left out for this issue, is a change of the board, which the operator decides.

Forecast 1h15m: flai gave 1h2m, a median times the size. Raised, since the earlier stories on the workflow file, S-0741, S-0755, S-0806, and S-0917, took 1h19m, 1h30m, 1h38m, and 1h56m of agent time. Kept below them, since this one adds no key and no new reader of the file. The delivery moves by the same 13m.

Cost of delay 45 USD a week: flai's figure, unchanged: 18m a cycle at 150 USD an hour, one cycle a week. It may be low, since S-1067 also planned around this limit and recorded no time for it.
