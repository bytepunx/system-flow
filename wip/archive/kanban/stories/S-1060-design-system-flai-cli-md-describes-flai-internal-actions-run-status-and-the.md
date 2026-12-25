---
id: S-1060
type: story
nature: remediation
title: design/system/flai-cli.md describes flai/internal/actions, run.status, and the run notification as if they exist
status: done
parent: E-0043
owner: alex
created: 2026-12-24T04:21:25Z
updated: 2026-12-25T23:03:47Z
transitions:
  - to: ready
    at: 2026-12-24T23:09:56Z
    by: alex
  - to: in-progress
    at: 2026-12-25T06:25:42Z
    by: agent-S-1060
  - to: review
    at: 2026-12-25T06:31:25Z
    by: agent-S-1060
  - to: validate
    at: 2026-12-25T23:03:24Z
    by: flai
  - to: done
    at: 2026-12-25T23:03:47Z
    by: alex
tags: [cli]
touches: [design/system/flai-cli.md, design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md, design/issues/I-0526-design-system-flai-cli-md-describes-flai-internal-actions-run-status-and-the.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 363
  priced_by: harness
  turns:
    - day: 2026-12-25
      work: 33
  subagents:
    - type: explorer
      runs: 1
      calls: 25
      cost: 0.1868
      last: 2026-12-25T06:26:40Z
  models:
    - model: claude-haiku-5-5
      input: 52
      output: 36837
      cache_read: 2269741
      cache_write: 144069
      cost: 0.1868
    - model: claude-opus-5-5
      input: 74
      output: 11196
      cache_read: 3432334
      cache_write: 117550
      cost: 1.8511
  strategic:
    - kind: planner
      seconds: 189
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 40
          output: 15383
          cache_read: 3445606
          cache_write: 215175
          cost: 2.7183
    - kind: orchestrator
      seconds: 96
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 32
          output: 252
          cache_read: 1307823
          cache_write: 150915
          cost: 0.5525
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-24T04:21:25Z
  value: 25
  by: planner-S-1060
  at: 2026-12-24T04:32:09Z
forecast:
  duration: 30m
  delivery: 2026-12-25T07:56:00Z
  basis: "Its own forecast of 30m; 5th in the pull order with an in-progress limit of 4, behind S-1014, S-1042, S-0241, S-1047, S-1056 and S-1057."
  by: flai
  at: 2026-12-25T06:25:29Z
finalized:
  by: orchestrator
  at: 2026-12-24T04:33:54Z
---
# S-1060 design/system/flai-cli.md describes flai/internal/actions, run.status, and the run notification as if they exist

## Goal

This story remediates [I-0526](../../../design/issues/I-0526-design-system-flai-cli-md-describes-flai-internal-actions-run-status-and-the.md), "design/system/flai-cli.md describes flai/internal/actions, run.status, and the run notification as if they exist". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0526 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0526 is closed with `flai issue close I-0526 --reason` saying what fixed it

## Tasks
- T-4508 flai-cli.md's section on actions describes only what main builds and words the rest as what ADR-0402 decides
- T-4509 ADR-0402 carries topics so that the packs of the stories it bears on select it
- T-4510 I-0526 is closed with a reason naming the reworded subsection and ADR-0402's topics

## Notes

Cost of delay inputs set by flai from I-0526. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-24T04:21:20Z, 0 days before this story; under one cycle counts as one).

### Planning

The fix proposed from the issue's one instance (TH-1606, finding 3):

- Reword `design/system/flai-cli.md` § Internal structure › Actions a message carries (ADR-0402). Keep in the present tense only what main builds. Word the rest as what ADR-0402 decides, in the voice that `design/system/flaiover-dashboard.md` § Actions a message carries (E-0043) already uses.
- Set ADR-0402's topics, which TH-1606 recommended too.

S-1030, which wrote the paragraph and the ADR, was accepted on 2026-12-24, so the defect is on main.

S-1031 is in progress. It builds `flai/internal/actions` and a run record, and its T-4385 rewrites the same subsection. It will likely land first, so T-4508 checks each claim against main as it stands then, rather than against this plan. A trial merge judges the shared file. No `after` on S-1031: this story writes what main holds, whatever that is, and does not build on S-1031's output.

No test is planned for criterion 1. The defect is prose that names code not yet built. A test for it would be a new `flai check` rule over every code path that `design/system` names, which needs a design decision of its own. T-4510 records this.

Touches, and where each came from:

| Touch | Source |
|-------|--------|
| `design/system/flai-cli.md` | Design: the title and I-0526 name it. |
| `design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md` | Design: TH-1606 asks for its topics. |
| `design/issues/I-0526-design-system-flai-cli-md-describes-flai-internal-actions-run-status-and-the.md`, `design/issues/summary.md` | Layout: criterion 2's `flai issue close` writes both. |

Not taken from `flai touches suggest`'s co-change list:

- `docs/users/flai.md` (76%), `docs/users/flai-reference.md` (23%), and `docs/operators/index.md` (29%): no user-facing behaviour changes.
- `design/adrs/README.md` (15%): the ADR index has no topics column.
- `design/system/flaiover-dashboard.md` (19%): its section is already worded as ADR-0402's decision.

No folder touch.

Figures:

- Forecast 30m, raised from `flai forecast`'s 7m. T-4508 has to read hostapi and serve code for five claims before it rewords them, and S-1031 landing first changes that answer. The close-out runs check and lint over four files. Delivery is flai's date, 41st in the pull order, plus the extra time.
- Cost of delay 25 USD a week, as `flai cod` gives it from flai's input of 10m lost per 168h cycle at 150 USD an hour. It stands: the input comes from the issue's one occurrence, and nothing argues for another figure.
- 2026-12-25T23:03:24Z: moved to validate: approved by alex at 2026-12-25T22:45:37Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
