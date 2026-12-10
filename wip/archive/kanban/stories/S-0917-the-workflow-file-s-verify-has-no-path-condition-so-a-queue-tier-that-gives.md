---
id: S-0917
type: story
nature: improvement
title: The workflow file's verify has no path condition, so a queue tier that gives when cannot be migrated and keeps both keys
status: done
owner: alex
created: 2026-12-09T00:06:27Z
updated: 2026-12-10T21:00:17Z
transitions:
  - to: ready
    at: 2026-12-09T05:12:12Z
    by: alex
  - to: backlog
    at: 2026-12-09T05:12:19Z
    by: alex
  - to: ready
    at: 2026-12-09T17:16:16Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-09T21:13:37Z
    by: agent-S-0917
  - to: review
    at: 2026-12-10T20:57:47Z
    by: agent-S-0917
  - to: done
    at: 2026-12-10T21:00:17Z
    by: orchestrator
blocked:
  - from: 2026-12-09T22:46:34Z
    until: 2026-12-09T22:50:41Z
    reason: awaiting the operator on TH-1433
  - from: 2026-12-09T22:51:06Z
    until: 2026-12-09T23:02:35Z
    reason: awaiting the operator on TH-1433
  - from: 2026-12-09T23:02:53Z
    until: 2026-12-10T01:54:42Z
    reason: awaiting the operator on TH-1433
  - from: 2026-12-10T01:55:24Z
    until: 2026-12-10T03:27:44Z
    reason: awaiting the operator on TH-1433
  - from: 2026-12-10T03:28:21Z
    until: 2026-12-10T20:35:25Z
    reason: awaiting the operator on TH-1433
tags: [flai, template]
touches: [design/system/workflow.md, design/adrs/README.md, flai/internal/workflow/suites.go, flai/internal/workflow/suites_test.go, flai/internal/workflow/fields.go, flai/internal/workflow/fields_test.go, flai/internal/workflow/baseline.go, flai/internal/workflow/baseline_test.go, flai/internal/workflow/rules.go, flai/internal/workflow/rules_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/check/check_workflow.go, flai/internal/check/workflow_test.go, flai/internal/verify/select.go, flai/internal/verify/select_test.go, flai/internal/verify/suites.go, flai/internal/verify/suites_test.go, flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/cmd/verify_test.go, flai/internal/workitem/rules_test.go, flai/internal/hostapi/verify_suites.go, flai/internal/hostapi/verify_suites_test.go, flai/cmd/accept_suites_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/mergequeue/batch_test.go, flai/internal/verify/behindmain.go, flai/internal/verify/behindmain_test.go, flai/internal/workitem/transition.go, flai/internal/workitem/transition_test.go, flai/internal/workflow/migrate.go, flai/internal/workflow/migrate_test.go, flai/internal/check/check_layout.go, flai/internal/check/tests_test.go, flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go, flai/internal/verify/manifest.go, flai/internal/verify/manifest_test.go, flai/cmd/accept_queue_tiers_test.go, docs/operators/settings.md, docs/operators/runbooks/change-the-board.md, docs/users/flai.md, design/system/project-manifest.md, design/system/flai-cli.md, flai/internal/workflow/baseline/board.md, template/root/design/workflows/board.md, template/CHANGELOG.md, scripts/close-out.sh, template/root/scripts/close-out.sh, design/issues/I-0429-the-workflow-file-s-verify-has-no-path-condition-so-a-queue-tier-that-gives.md, design/adrs/0359-a-transition-s-verify-gives-when-path-patterns-per-suite-so-that-while-the.md, docs/operators/index.md, design/issues/I-0463-flai-check-finds-manifest-tests-retired-outside-the-story-at-close-out.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 6965
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 3
      test_runs: 1
      work: 79
    - day: 2026-12-10
      ceremony: 4
      work: 66
  models:
    - model: claude-opus-5-5
      input: 2714
      output: 328911
      cache_read: 54807307
      cache_write: 3461663
      cost: 37.6783
    - model: claude-sonnet-5-5
      input: 22
      output: 7129
      cache_read: 603093
      cache_write: 88880
      cost: 0.3538
  strategic:
    - kind: planner
      seconds: 9
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 1062
          cache_read: 250407
          cache_write: 5309
          cost: 0.1138
    - kind: orchestrator
      seconds: 251
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 54
          output: 379
          cache_read: 2022006
          cache_write: 348722
          cost: 0.8093
        - model: claude-sonnet-5-5
          input: 12
          output: 68
          cache_read: 187677
          cache_write: 62473
          cost: 0.2117
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: orchestrator
    at: 2026-12-09T05:05:16Z
  value: 12.5
  by: planner-S-0917
  at: 2026-12-09T05:10:52Z
forecast:
  duration: 2h30m
  delivery: 2026-12-10T00:46:00Z
  basis: "Its own forecast of 2h30m; 1st in the pull order with an in-progress limit of 2, behind S-0922."
  by: flai
  at: 2026-12-09T21:13:33Z
finalized:
  by: alex
  at: 2026-12-09T05:12:03Z
---
# S-0917 The workflow file's verify has no path condition, so a queue tier that gives when cannot be migrated and keeps both keys

## Goal

This story remediates [I-0429](../../../design/issues/I-0429-the-workflow-file-s-verify-has-no-path-condition-so-a-queue-tier-that-gives.md), "The workflow file's verify has no path condition, so a queue tier that gives when cannot be migrated and keeps both keys". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0429 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0429 is closed with `flai issue close I-0429 --reason` saying what fixed it

## Tasks
- T-3867 Record the path condition on a transition's verify, and the retirement of queue and when, in an ADR refining ADR-0312 §2 and ADR-0323
- T-3871 Parse and check the path condition on a transition's verify in the workflow file
- T-3874 The close-out and the move's verified rule need a suite verify's when names only for a story it matches
- T-3878 The acceptance's gates and the merge queue's eligibility read verify's when on the transition they judge
- T-3880 Carry a queue tier's when over to verify's when in the mapping, the check's advice, and the upgrade, and ignore queue and when once the file decides
- T-3885 Document verify's when and the retired queue and when for operators, users, and the template's workflow file
- T-3888 Move this repository's integration and smoke from queue and when to verify's when in design/workflows/board.md, with no change to what any step runs
- T-3894 Close I-0429 with the reason that verify's when now carries a queue tier's when, and queue and when are retired

## Notes

### Planning

The fix proposed, from I-0429's instance and TH-1336: a transition's `verify` gains `when`, a map from a suite to path patterns. A move needs that suite only for a story whose claim or changed paths match, and otherwise leaves it to the merge queue's batch. ADR-0323's mapping carries a `queue` tier's `when` over to it, and `queue` and `when` are then ignored once the workflow file decides. T-3867 records it in an ADR before any code changes.

Touches. S-0917 declared none. Each comes from one of three sources:

- Design: `design/system/workflow.md` § "What stands in place of queue and when (S-0813)", ADR-0323 §5's ADRs 0174, 0221, and 0233, and I-0429's file.
- Layout, from an explorer's read of the code:
  - the workflow parser, its strict key list, and its clones: `suites.go`, `fields.go`, `baseline.go`, `rules.go`, `front-matter-fields.txt`;
  - the close-out and the move's rule: `verify/suites.go`, `story.go`, `cmd/verify.go`, `workitem/rules.go`, `hostapi/verify_suites.go`;
  - the acceptance's gates: `transition.go`, `preview/accept.go`, `behindmain.go`, `cmd/accept.go`, `mergequeue/eligible.go`;
  - the migration and the retirement: `migrate.go`, `check_layout.go`, `upgrade.go`, `verify/manifest.go`;
  - the documents and this repository's `system-flow.yaml`, `design/workflows/board.md`, and `tooling.md`'s project addition;
  - each file's tests beside it.
- Co-change: `flai touches suggest` listed `design/adrs/README.md`, which the new ADR regenerates, and `template/CHANGELOG.md`, which the template's changed workflow file and close-out script need. Its other entries are hubs this story has no reason to change.

The new ADR's file is not named yet; it joins T-3867's touches when that task closes. No folder touch is kept.

Forecast: 2h30m. `flai forecast` gave 2h4m at size 66. I raised it because S-0813 took 2h22m of agent work on the same mapping, check, and upgrade code. This story adds a parser key and three groups of readers on top of that. Its close-out also runs `integration` and `smoke`, which take about twelve minutes.

Cost of delay: 12.50 USD a week, as `flai cod` gives it from the 5m time-lost input set on TH-1401.

No `after`: this story reads no output of another open story.

### Accepted by the orchestrator

- Verified: 806324a03ec1b7c74adffa6e0c43852e7ab790ee
- At: 2026-12-10T21:00:17Z

Verdict: both criteria are met at 806324a03ec1b7c74adffa6e0c43852e7ab790ee; no defect and no broken convention found.

- 1: flai/internal/workflow/suites.go, flai/internal/workflow/migrate.go, flai/internal/verify/suites.go, flai/internal/verify/story.go, flai/internal/verify/manifest.go, flai/internal/workitem/transition.go, flai/internal/preview/accept.go, flai/internal/hostapi/verify_suites.go, flai/internal/verify/behindmain.go, flai/internal/mergequeue/eligible.go, flai/internal/check/check_layout.go, flai/internal/upgrade/upgrade.go, flai/internal/verify/story_test.go, flai/cmd/verify_test.go
- 2: design/issues/I-0429-the-workflow-file-s-verify-has-no-path-condition-so-a-queue-tier-that-gives.md
