---
id: S-1156
type: story
nature: remediation
title: flai's move with a reason appends its note straight after the item's last line, so Notes that end in a table fail MD058 and Notes that end in a paragraph fail MD032
status: ready
owner: alex
created: 2027-01-02T08:59:14Z
updated: 2027-01-02T11:14:40Z
transitions:
  - to: ready
    at: 2027-01-02T11:14:40Z
    by: orchestrator
tags: [flai, workflow]
topics: [workflow]
touches: [flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/storygit/itemmerge.go, flai/internal/storygit/itemmerge_test.go, design/system/work-hierarchy.md, design/system/workflow.md, design/issues/I-0527-flai-s-move-with-a-reason-appends-its-note-straight-after-the-item-s-last-line.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 147
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 24
          output: 15745
          cache_read: 2050627
          cache_write: 230997
          cost: 2.5731
    - kind: orchestrator
      seconds: 124
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 24
          output: 217
          cache_read: 1380390
          cache_write: 121311
          cost: 1.8993
cost_of_delay:
  inputs:
    time_lost_per_cycle: 8m
    by: flai
    at: 2027-01-02T08:59:14Z
  value: 20
  by: planner-S-1156
  at: 2027-01-02T11:11:16Z
forecast:
  duration: 40m
  delivery: 2027-01-04T06:06:00Z
  basis: "Its own forecast of 40m; 35th in the pull order with an in-progress limit of 2, behind S-1115, S-1240, S-1152, S-0997, S-1148, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154 and S-1155."
  by: flai
  at: 2027-01-02T11:12:49Z
finalized:
  by: orchestrator
  at: 2027-01-02T11:13:18Z
---
# S-1156 flai's move with a reason appends its note straight after the item's last line, so Notes that end in a table fail MD058 and Notes that end in a paragraph fail MD032

## Goal

This story remediates [I-0527](../../../design/issues/I-0527-flai-s-move-with-a-reason-appends-its-note-straight-after-the-item-s-last-line.md), "flai's move with a reason appends its note straight after the item's last line, so Notes that end in a table fail MD058 and Notes that end in a paragraph fail MD032". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0527 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0527 is closed with `flai issue close I-0527 --reason` saying what fixed it

## Tasks
- T-5008 A move with a reason puts a blank line before its note unless the body already ends in a move note
- T-5009 The rebase's work item merge settles move notes that follow a blank line, and I-0527 is closed

## Notes

Cost of delay inputs set by flai from I-0527. time_lost_per_cycle 8m: 10m per occurrence × 1 occurrence ÷ 1.3 cycles of 168h (first reported 2026-12-24T06:05:27Z, 9.1 days before this story).

### Planning

**Proposed solution.** The fix I-0527's instance proposes: a blank line goes before a move's note, unless the body already ends in a move note. The cause still stands on main, in `appendNote` of `flai/internal/workitem/rules.go`.

**What the issue does not say.** The rebase's work item merge (ADR-0360 §1, S-0922) takes one side's additions only when every added line is a move note. A blank line before the note would make it refuse, and each send-back would again stop the story's next rebase. So the merge changes in the same story, in T-5009.

**Left out.**

- Items already written: no file under `wip/` has a move note straight under a table today, and this repository turns MD032 off.
- flai's own lint: it has neither MD058 nor MD032, so it did not catch this. Adding them is a story of its own.
- A new ADR: ADR-0360's decision stands.

**Tasks.** Two layers: T-5008 (the note's writer), then T-5009 (the rebase merge, and the issue). T-5009 uses the matcher T-5008 exports.

**Touches.**

- `flai/internal/workitem/rules.go`: layout, the one file that names `appendNote`.
- `flai/internal/workitem/rules_test.go`: co-change, 18 of 34 commits, and the test file the issue names.
- `flai/internal/storygit/itemmerge.go` and its test: design, ADR-0360 §1, and the layout.
- `design/system/work-hierarchy.md`: design, the body structure of an item.
- `design/system/workflow.md`: design, the paragraph on a rebase that stops on a work item file.
- The issue's file and `design/issues/summary.md`: the second criterion.
- Left out, though co-change lists them: `flai/internal/mcpserver/server.go`, `flai/cmd/move.go`, `flai/internal/workitem/transition.go`, `design/system/flai-cli.md`, and the users' guides, since no command, flag, or answer changes.

**Forecast.** 40m, flai's figure, unchanged. S-0906 and S-0928, in the same code with as many touches, took 45m and 46m.

**Cost of delay.** 20 USD a week, flai's figure from the 8m of time lost per cycle at 150 USD an hour, unchanged. The issue has one occurrence, which stopped every close-out of a project until a person fixed the line.

**After.** None. Everything this story reads is on main.
