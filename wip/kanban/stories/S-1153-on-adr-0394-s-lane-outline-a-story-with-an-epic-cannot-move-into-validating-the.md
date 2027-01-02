---
id: S-1153
type: story
nature: remediation
title: "On ADR-0394's lane outline a story with an epic cannot move into validating: the epic follows it, and the epic's review-to-validating move needs children-closed"
status: ready
owner: alex
created: 2027-01-02T08:59:11Z
updated: 2027-01-02T12:08:20Z
transitions:
  - to: ready
    at: 2027-01-02T11:00:35Z
    by: orchestrator
tags: []
topics: [workflow, testing]
touches: [flai/internal/workitem/follow_test.go, flai/internal/serve/lane_test.go, flai/cmd/testdata/e2e-suites-board.md, docs/operators/runbooks/change-the-board.md, design/system/workflow.md, design/issues/I-0503-on-adr-0394-s-lane-outline-a-story-with-an-epic-cannot-move-into-validating-the.md, design/issues/summary.md]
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
      seconds: 214
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 36
          output: 22886
          cache_read: 3142699
          cache_write: 332915
          cost: 3.7497
    - kind: orchestrator
      seconds: 168
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 14
          output: 146
          cache_read: 1307688
          cache_write: 31643
          cost: 1.6998
        - model: claude-sonnet-5-6
          input: 10
          output: 63
          cache_read: 191927
          cache_write: 82615
          cost: 0.1338
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: flai
    at: 2027-01-02T08:59:11Z
  value: 12.5
  by: planner-S-1153
  at: 2027-01-02T10:57:56Z
forecast:
  duration: 36m
  delivery: 2027-01-02T14:10:00Z
  basis: "Its own forecast of 36m; 5th in the pull order with an in-progress limit of 2, behind S-1148, S-1160, S-1167, S-1159, S-1156 and S-1118."
  by: flai
  at: 2027-01-02T12:08:20Z
finalized:
  by: orchestrator
  at: 2027-01-02T11:00:29Z
---
# S-1153 On ADR-0394's lane outline a story with an epic cannot move into validating: the epic follows it, and the epic's review-to-validating move needs children-closed

## Goal

This story remediates [I-0503](../../../design/issues/I-0503-on-adr-0394-s-lane-outline-a-story-with-an-epic-cannot-move-into-validating-the.md), "On ADR-0394's lane outline a story with an epic cannot move into validating: the epic follows it, and the epic's review-to-validating move needs children-closed". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0503 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0503 is closed with `flai issue close I-0503 --reason` saying what fixed it

## Tasks
- T-4995 Tests hold that an epic follows its last open story into the state the acceptance leaves from, on every board flai ships or gives as an example
- T-4996 The board runbook's integration example lets an epic follow its last story, and the runbook and the design say why
- T-4997 I-0503 is closed with what fixed it

## Notes

Cost of delay inputs set by flai from I-0503. time_lost_per_cycle 5m: 10m per occurrence × 1 occurrence ÷ 2.1 cycles of 168h (first reported 2026-12-18T19:08:29Z, 14.6 days before this story).

### Planning

**What is left of the issue.** The boards flai runs are already right. S-1012 and S-1013 took `children-closed` off the epic's move into the lane, as ADR-0397 §5 decides: on the fixture `validating-board.md`, the template's board, and this repository's. Five epics, E-0042 to E-0046, have since followed a story into the lane here. Two things remain:

- The same fault is in the whole `integration` example of `docs/operators/runbooks/change-the-board.md`, and in its copy for the tests, `flai/cmd/testdata/e2e-suites-board.md`. Both give epics and stories one move into the state the acceptance leaves from, with `children-closed`. By the code, an epic's last open story is refused there. The planner did not run it.
- No test was found that moves an epic into the lane by its story. The lane's pull tests keep the epic behind or take the story out of it.

**Proposed solution.** Take `children-closed` off the epic's move in both examples, and add the tests. Say the rule in the runbook and in `design/system/workflow.md`. Change no flai code.

**Tasks.** Two layers: T-4995 (tests and the example board) and T-4996 (runbook and design) together, then T-4997 (close the issue).

**Touches.**

- `flai/internal/workitem/follow_test.go`: layout, the tests of how an epic follows.
- `flai/internal/serve/lane_test.go`: layout, the tests of the lane's pull. Its comment still describes the fault.
- `flai/cmd/testdata/e2e-suites-board.md`: layout, a board that still has the fault.
- `docs/operators/runbooks/change-the-board.md`: layout, the example that still has the fault.
- `design/system/workflow.md`: co-change, 16 of 30 commits, and the design that says where an epic goes.
- The issue's file and `design/issues/summary.md`: the second criterion.
- Left out, though co-change lists them: `docs/users/flai.md` and `design/system/flai-cli.md`, since no command changes, and the template's board, which is right already.

**Forecast.** 36m, flai's figure, unchanged. S-1110, S-1146, and S-1235 changed only tests and their issue files, and took 22, 27, and 34 minutes. This story adds two documents.

**Cost of delay.** 12.50 USD a week, flai's figure from the 5m of time lost per cycle at 150 USD an hour, unchanged. It is likely high: the issue has one occurrence, before the boards were corrected.

**After.** None. Everything this story reads is on main.
