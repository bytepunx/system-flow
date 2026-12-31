---
id: S-1099
type: story
nature: improvement
title: A story that adds a work-item front-matter field cannot use it on its own item before the flai that knows it is released
status: done
owner: alex
created: 2026-12-30T12:33:04Z
updated: 2026-12-31T06:14:40Z
transitions:
  - to: ready
    at: 2026-12-30T14:56:13Z
    by: alex
  - to: in-progress
    at: 2026-12-31T04:30:10Z
    by: agent-S-1099
  - to: review
    at: 2026-12-31T06:03:48Z
    by: agent-S-1099
  - to: validate
    at: 2026-12-31T06:06:55Z
    by: flai
  - to: done
    at: 2026-12-31T06:14:40Z
    by: orchestrator
blocked:
  - from: 2026-12-31T04:30:11Z
    until: 2026-12-31T04:33:56Z
    reason: awaiting the operator on TH-1777
  - from: 2026-12-31T04:39:14Z
    until: 2026-12-31T04:40:07Z
    reason: awaiting the operator on TH-1777
tags: [cli]
topics: [workflow, acceptance]
touches: [design/adrs/README.md, flai/internal/check/pending_fields.go, flai/internal/check/pending_fields_test.go, flai/internal/check/story.go, flai/internal/check/scope.go, flai/internal/check/check_test.go, flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/internal/mergequeue/preflight.go, flai/internal/mergequeue/preflight_test.go, flai/cmd/check.go, flai/cmd/check_test.go, docs/users/flai-reference.md, flai/internal/workitem/kept.go, flai/internal/workitem/kept_test.go, design/system/server-performance.md, design/system/work-hierarchy.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, design/conventions/code-quality.md, design/issues/I-0561-a-story-that-adds-a-work-item-front-matter-field-cannot-use-it-on-its-own-item.md, design/issues/I-0566-flai-check-finds-item-unknown-field-outside-the-story-at-close-out.md, design/issues/summary.md, design/adrs/0424-flai-check-passes-over-a-work-item-s-unknown-field-that-main-or-the-item-s-own.md, flai/cmd/check_stats_test.go, flai/internal/check/check.go, flai/internal/check/check_items.go, flai/internal/check/check_roles.go]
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
  seconds: 5625
  priced_by: harness
  turns:
    - day: 2026-12-31
      test_runs: 7
      work: 46
  subagents:
    - type: verifier
      runs: 2
      calls: 17
      cost: 1.0363
      last: 2026-12-31T05:58:14Z
  models:
    - model: claude-opus-5-6
      input: 1851
      output: 70857
      cache_read: 12683127
      cache_write: 644024
      cost: 9.1134
    - model: claude-sonnet-5-6
      input: 38
      output: 22621
      cache_read: 1350535
      cache_write: 269987
      cost: 1.0363
  strategic:
    - kind: orchestrator
      seconds: 316
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 49
          output: 313
          cache_read: 1891319
          cache_write: 397355
          cost: 2.9041
        - model: claude-sonnet-5-6
          input: 16
          output: 125
          cache_read: 452831
          cache_write: 114889
          cost: 0.2983
cost_of_delay:
  inputs:
    time_lost_per_cycle: 36m
    by: flai
    at: 2026-12-30T12:33:04Z
  value: 90
  by: planner-S-1099
  at: 2026-12-30T13:23:25Z
forecast:
  duration: 1h30m
  delivery: 2026-12-30T20:47:00Z
  basis: "Its own forecast of 1h30m; 3rd in the pull order with an in-progress limit of 2, behind S-1092, S-1101, S-1098 and S-1100."
  by: flai
  at: 2026-12-30T16:54:37Z
finalized:
  by: alex
  at: 2026-12-30T14:55:48Z
evidence:
  - criterion: The cause I-0561 describes no longer occurs, with a test that reproduces it where one fits
    commit: d252a246eabd4b5c38260df5630324ad622e72fe
    files: [flai/internal/check/pending_fields.go, flai/internal/check/pending_fields_test.go, flai/internal/mergequeue/preflight.go, flai/internal/mergequeue/preflight_test.go, flai/internal/workitem/kept.go]
    test: "TestAStoryUsesTheFieldItsBranchAdds, against git, in flai test --suite integration-changed; TestThePreflightDoesNotHoldOnAFieldAStorysBranchAdds and TestAKeptFileOfAFlaiWithMoreFieldsLosesNoField in the close-out"
    by: agent-S-1099
    at: 2026-12-31T06:03:45Z
  - criterion: "I-0561 is closed with `flai issue close I-0561 --reason` saying what fixed it"
    commit: d252a246eabd4b5c38260df5630324ad622e72fe
    files: [design/issues/I-0561-a-story-that-adds-a-work-item-front-matter-field-cannot-use-it-on-its-own-item.md]
    test: "flai check --strict --story S-1099 in the close-out; the verifier read the reason"
    by: agent-S-1099
    at: 2026-12-31T06:03:46Z
---
# S-1099 A story that adds a work-item front-matter field cannot use it on its own item before the flai that knows it is released

## Goal

This story remediates [I-0561](../../../design/issues/I-0561-a-story-that-adds-a-work-item-front-matter-field-cannot-use-it-on-its-own-item.md), "A story that adds a work-item front-matter field cannot use it on its own item before the flai that knows it is released". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0561 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0561 is closed with `flai issue close I-0561 --reason` saying what fixed it

## Tasks
- T-4741 flai check passes over an item's unknown field that main or the item's own story branch knows, by an ADR
- T-4742 The kept items file is a miss for a flai that reads other item fields than the flai that wrote it
- T-4743 The design, the guides, and the code-quality rules say how a story uses the front-matter field it adds on its own item
- T-4744 I-0561 is closed with what fixed it, and I-0566, the same finding met by other stories' close-outs, with it

## Notes

Cost of delay inputs set by flai from I-0561. time_lost_per_cycle 36m: 18m per occurrence × 2 occurrences ÷ 1 cycle of 168h (first reported 2026-12-28T23:13:54Z, 1.6 days before this story; under one cycle counts as one).

### Planning

Planned by planner-S-1099 on 2026-12-30. The plan is summarised in its thread on this story, which asks the operator to confirm the solution.

The cause, read in the code. An item's file lives in the main checkout's `wip/`, which every checkout's flai reads. `flai check` reports a key its own flai does not know as an error. A field that only the story's branch knows is then an error to each of these:

- The lane's preflight, which holds the lane on any error in main. It checks again with a flai built from main, which does not know the field either. The story that would teach it cannot land.
- CI's check of a published main.
- Every other story's close-out, as a note it records in an issue (I-0566).

The proposed solution: the finding is advisory when main's head or the item's own story branch lists the field in its `front-matter-fields.txt`, and stays an error otherwise. The cache of parsed items stops hiding a field from a flai that knows it.

S-1097 is not enough: it has the state job run the branch's flai, which settles the issue's second instance and none of the three above. This story reads nothing S-1097 writes, so it has no `after`.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `flai/internal/check/pending_fields.go` and its test | Layout: new files for the pass over the result. |
| `flai/internal/check/story.go`, `flai/internal/verify/story.go`, `flai/internal/mergequeue/preflight.go`, and the tests of the last two | Layout: the three places that run the check with a runner. |
| `flai/internal/check/scope.go` and `scope_test.go` | Design: what a scoped check leaves out. Co-change 21%. |
| `flai/internal/check/check_test.go` | Layout: `TestMonorepoIsClean`, which CI runs on main. |
| `flai/cmd/check.go`, its test, `docs/users/flai-reference.md` | Co-change 16%, 13%, and 27%: the command's help and what it records. |
| `flai/internal/workitem/kept.go` and `kept_test.go` | Design: D-0807, the cache that held the lane. |
| `design/system/work-hierarchy.md`, `design/system/flai-cli.md`, `docs/users/flai.md`, `docs/operators/index.md` | Design: each says every unknown field is an error, or how items are cached. |
| `design/system/server-performance.md` | Design: the kept items file's format. |
| `design/conventions/code-quality.md` | Goal: the stated way the issue asks for, where a story's agent reads it. |
| `design/adrs/README.md` | Design: the new ADR's index row. The ADR's own file has no number yet. |
| I-0561's file, I-0566's file, and `design/issues/summary.md` | Criterion 2, and the same finding with no story of its own. |

Left out, with why:

- `flai/internal/check/check_items.go` and `check_roles.go`: `Run` runs no command, so the rule stays as it is and the pass follows it.
- `flai/internal/workitem/unknown.go`, `item.go`, and `front-matter-fields.txt`, co-change 11% to 15%: no field is added.
- `flai/internal/taskdone/taskdone.go`: it checks through `RunScoped`, or by `flai.command`.
- `design/system/workflow.md`, `project-manifest.md`, `flaiover-dashboard.md`, `metrics.md`, `docs/users/flaiover.md`, and `docs/operators/settings.md`, co-change 8% to 20%: none says what an unknown field does to a check, and no setting changes.

Forecast 1h30m: flai gave 59m, a median times the size. Raised, since this is two code changes with real-git tests, an ADR, and six documents. S-1097, with one code change and five documents, is forecast at 1h9m. S-1073, in the same area, took 1h28m of agent time. The delivery moves by the same 31m.

Cost of delay 90 USD a week: flai's figure, unchanged. It may be low, since I-0566 records its occurrences with no time. It may be high, since the second instance is also counted by S-1097's issue. Neither is measured, so neither moves it.
- 2026-12-31T06:06:55Z: moved to validate: approved by orchestrator at 2026-12-31T06:05:58Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: d252a246eabd4b5c38260df5630324ad622e72fe
- Lane: S-1099-20261231T060656Z
- Enqueued verified: d252a246eabd4b5c38260df5630324ad622e72fe
- At: 2026-12-31T06:14:40Z

Verdict: both criteria are met at d252a246eabd4b5c38260df5630324ad622e72fe and nothing blocks acceptance; the close-out passed every step there. TestAStoryUsesTheFieldItsBranchAdds skips under -short, so the close-out did not run it; the story's agent cites its integration-changed run, which the verifier did not confirm.

- 1: flai/internal/check/pending_fields.go, flai/internal/check/pending_fields_test.go, flai/internal/check/story.go, flai/internal/check/scope.go, flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/internal/mergequeue/preflight.go, flai/internal/mergequeue/preflight_test.go, flai/internal/workitem/kept.go, flai/internal/workitem/kept_test.go, flai/cmd/check_test.go
- 2: design/issues/I-0561-a-story-that-adds-a-work-item-front-matter-field-cannot-use-it-on-its-own-item.md, design/issues/summary.md
