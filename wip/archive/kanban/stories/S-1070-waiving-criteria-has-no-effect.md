---
id: S-1070
type: story
nature: remediation
title: Waiving criteria has no effect
status: done
owner: alex
created: 2026-12-28T23:29:45Z
updated: 2026-12-29T21:29:50Z
transitions:
  - to: ready
    at: 2026-12-28T23:29:47Z
    by: alex
  - to: in-progress
    at: 2026-12-29T06:20:28Z
    by: agent-S-1070
  - to: review
    at: 2026-12-29T07:56:07Z
    by: agent-S-1070
  - to: validate
    at: 2026-12-29T08:15:56Z
    by: flai
  - to: in-progress
    at: 2026-12-29T08:15:57Z
    by: flai
  - to: review
    at: 2026-12-29T09:03:26Z
    by: system-flow
  - to: in-progress
    at: 2026-12-29T18:42:18Z
    by: alex
  - to: review
    at: 2026-12-29T21:02:03Z
    by: system-flow
  - to: validate
    at: 2026-12-29T21:28:29Z
    by: flai
  - to: done
    at: 2026-12-29T21:29:50Z
    by: orchestrator
tags: [dashboard, cli]
topics: [workflow, review]
touches: [design/adrs/README.md, design/system/workflow.md, design/system/work-hierarchy.md, design/system/strategic-agents.md, design/system/flai-cli.md, flai/internal/workitem/waivers.go, flai/internal/workitem/waivers_test.go, flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/workitem/workitem_test.go, flai/internal/workitem/item.go, flai/internal/workflow/rules.go, flai/internal/check/check_items.go, flai/internal/check/check_docs.go, flai/internal/check/items_test.go, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/waivers.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/CriterionWaiver.svelte, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", design/system/flaiover-dashboard.md, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/preview/accept_workflow_test.go, flai/internal/preview/orchestrator.go, flai/internal/preview/evidence_test.go, flai/internal/hostapi/writes_test.go, flai/cmd/accept_waived_test.go, flai/cmd/workitems_test.go, flai/cmd/criteria.go, flai/cmd/accept.go, flai/cmd/queue.go, flai/internal/itemedit/criteria.go, flai/internal/mcpserver/accept.go, flai/internal/mcpserver/queue.go, docs/users/flai-reference.md, template/root/design/conventions/work-management.md, design/conventions/work-management.md, template/root/design/conventions/strategic-agents.md, design/conventions/strategic-agents.md, template/root/design/workflows/roles/orchestrator.md, design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/orchestrator.md, flai/internal/harness/harness_test.go, template/CHANGELOG.md, docs/users/flai.md, docs/users/flaiover.md, docs/users/conventions.md, design/adrs/0406-a-criterion-the-operator-waived-holds-neither-the-acceptance-nor-the-validating.md, "flaiover/src/routes/api/items/[id]/criteria/+server.ts", flai/cmd/accept_formula_test.go, flai/cmd/accept_orchestrator_test.go, flai/cmd/guard.go, flai/internal/guard/guard_rules.go, flai/internal/hostapi/writes_items.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/server.go, flai/internal/mergequeue/state.go, design/issues/I-0543-flaiover-s-writes-test-of-the-built-flai-fails-at-random-with-the-run-could-not.md, design/issues/summary.md, flai/internal/mcpserver/resolve.go, design/components/flaiover/src/lib/components/BoardCard.examples.json, flaiover/src/lib/components/CriterionWaiver.svelte.test.ts, design/issues/I-0577-testastorysentbackontheoperatorsreplygetsitsagentinitssessiononce-fails-in-a.md, flai/internal/actions/refusal.go, design/components/flaiover/src/lib/components/WaiverAsk.examples.json]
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
  seconds: 17724
  priced_by: harness
  empty_wakes: 1
  turns:
    - day: 2026-12-29
      test_runs: 9
      empty_wakes: 1
      work: 284
  subagents:
    - type: general-purpose
      runs: 5
      calls: 65
      cost: 3.7168
      last: 2026-12-29T07:05:43Z
    - type: verifier
      runs: 3
      calls: 42
      cost: 2.4225
      last: 2026-12-29T21:00:06Z
  models:
    - model: claude-opus-5-6
      input: 6501
      output: 233048
      cache_read: 65305860
      cache_write: 2698411
      cost: 34.9903
    - model: claude-sonnet-5-6
      input: 94
      output: 42956
      cache_read: 5289999
      cache_write: 585502
      cost: 2.4225
  strategic:
    - kind: planner
      seconds: 289
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 40
          output: 32657
          cache_read: 5325563
          cache_write: 422685
          cost: 5.0999
    - kind: orchestrator
      seconds: 376
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 62
          output: 533
          cache_read: 2738934
          cache_write: 382603
          cost: 3.7368
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: alex
    at: 2026-12-28T23:29:45Z
  value: 75
  by: planner-S-1070
  at: 2026-12-28T23:34:04Z
forecast:
  duration: 1h45m
  delivery: 2026-12-29T08:16:00Z
  basis: "Its own forecast of 1h45m; 1st in the pull order with an in-progress limit of 4, behind S-1014 and S-1069."
  by: flai
  at: 2026-12-29T06:19:36Z
evidence:
  - criterion: When an operator has waived criteria, it should no longer be treated as a blocker for acceptance in the review stage
    commit: f56a5fcb8fe90b102602987f5ff768b1798cfe2e
    files: [flai/internal/workitem/waivers.go, flai/internal/workitem/rules.go, flai/internal/preview/accept.go, flai/internal/mergequeue/eligible.go, flai/internal/preview/orchestrator.go, flaiover/src/lib/review.ts, flaiover/src/lib/components/Review.svelte]
    test: TestAWaivedStoryIsAcceptedInOneStepOnTheBaseline, TestTheAcceptancePreviewPassesOverAWaivedCriterion, TestTheOrchestratorAcceptsAWaivedStoryOnItsTickedCriterionsEvidence, TestAWaivedCriterionHoldsNoStoryOutOfTheQueue, and Review.svelte.test.ts's 'turns Accept on with a waiver, and off as it ends'
    by: system-flow
    at: 2026-12-29T21:01:55Z
  - criterion: As long as all criteria for a story are either met or waived, the story can be approved, validated (against satisfied criteria), and published
    commit: f56a5fcb8fe90b102602987f5ff768b1798cfe2e
    files: [flai/cmd/accept_waived_test.go, flai/internal/workitem/rules.go, flai/internal/preview/accept.go, flai/internal/check/check_items.go]
    test: "TestAWaivedStoryIsApprovedValidatedLandedAndPendingARelease: approved, into the lane, landed, archived, and listed by flai release --pending --dry-run; no test publishes the release, whose code reads no criteria"
    by: system-flow
    at: 2026-12-29T21:01:56Z
  - criterion: Story's with one or more unsatisfied criterion that have not been waived should still block acceptance during review
    commit: f56a5fcb8fe90b102602987f5ff768b1798cfe2e
    files: [flai/cmd/accept_waived_test.go, flai/internal/mergequeue/eligible.go, flai/internal/preview/accept.go, flai/internal/preview/orchestrator.go]
    test: TestAnAcceptanceIsRefusedOnACriterionNeitherTickedNorWaived and TestALaneLandingIsRefusedOnceTheWaiverIsEnded, the waiver ended or never given
    by: system-flow
    at: 2026-12-29T21:01:58Z
---
# S-1070 Waiving criteria has no effect

## Goal

When an operator waves criteria it is noted and captured but it does not satisfy the check at review. This requires the operator to edit the story and hand-tick the criteria in order for it to pass - subverting the purpose of waving it in the first place.

## Acceptance criteria
- [x] When an operator has waived criteria, it should no longer be treated as a blocker for acceptance in the review stage
- [x] As long as all criteria for a story are either met or waived, the story can be approved, validated (against satisfied criteria), and published
- [x] Story's with one or more unsatisfied criterion that have not been waived should still block acceptance during review

## Tasks
- T-4577 Record the decision that a criterion the operator waived holds neither the acceptance nor the validating lane
- T-4578 The criteria-ticked rule and flai check pass over a waived criterion at done
- T-4579 The review page counts a waived criterion as satisfied, and a waiver given there turns Accept on with no reload
- T-4580 The acceptance preview, the merge queue, and the orchestrator's acceptance pass over a waived criterion
- T-4581 A story with a waived criterion is approved, validated, landed, and published end to end, and flai's help says so
- T-4582 The conventions, the orchestrator's role, and the user guides say a waived criterion no longer waits for a tick

## Notes

### Planning

Planned by planner-S-1070 on 2026-12-28 against the code on main.

What the code does today:

- A waiver is read in one place alone, the `criteria-ticked` rule on moves that are not into done (`openCriteria`, `flai/internal/workitem/rules.go`). That is ADR-0379 item 6 as decided for S-0969, so this story changes a recorded decision, and T-4577 records it.
- Five other places judge the boxes with no waiver: the merge queue's and the lane's reason (`mergequeue/eligible.go`), the acceptance preview (`preview/accept.go`), the orchestrator's acceptance and its evidence (`preview/orchestrator.go`), `flai check`'s `story.unchecked`, and the review page's `acceptHolds`.
- `story.unchecked` is an error on a done story, the archive included. If the acceptance alone changed, the first story landed with a waiver would fail `flai check --strict` on main.
- A waiver given on the review page reads the item again but not the preview, so Accept would stay off until a reload.
- S-1056 is the case that shows it: criteria 2 and 3 were waived, and TH-1653 asked for them to be ticked all the same.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `workitem/waivers.go`, `rules.go`, `item.go`, `workflow/rules.go`, `check/check_items.go`, `check_docs.go`, `mergequeue/eligible.go`, `preview/accept.go`, `preview/orchestrator.go`, all under `flai/internal` | Layout: each reader of a criterion's tick or waiver on the way to done |
| `flaiover/src/lib/review.ts`, `waivers.ts`, `Review.svelte`, `CriterionWaiver.svelte`, and the item page | Layout: the dashboard's readers of the same |
| Each test file beside those, with `flai/cmd/queue_test.go`, `workitems_test.go`, and `flai/internal/hostapi/writes_test.go` | Co-change and layout: some waive a criterion only to reach review and then expect it to block |
| `flai/cmd/accept_waived_test.go` | New: the end-to-end cases of the three criteria |
| `flai/cmd/criteria.go`, `accept.go`, `queue.go`, `flai/internal/itemedit/criteria.go`, `mcpserver/accept.go`, `mcpserver/queue.go`, `docs/users/flai-reference.md` | Layout: help and tool text that asks for every criterion ticked |
| `design/system/` files, `docs/users/` files, `design/adrs/README.md` | Design: the documents that state the rule |
| `work-management.md`, `strategic-agents.md`, and their template copies, the orchestrator's role file in its three copies, `harness_test.go`, `template/CHANGELOG.md` | Design: the orchestrator is told to match every criterion to files, so it would hold a waived one whatever flai allows |

Not taken: the other paths `flai touches suggest` lists, such as `docs/operators/settings.md`, since no setting, flag, or host method changes; `design/workflows/board.md` and the workflow baseline, whose words speak only of the move to review; and the guard, which refuses agents a waiver as before. A pull request's body still shows a waived box unticked, since the box is.

No folder touch. The new ADR's file has no name yet: `flai adr new --commit` adds it to the touches.

`after`: none. S-1064, in review, changes `rules.go`, `review.ts`, and `Review.svelte` for evidence on ticks, and S-1066 makes the review page follow every change. This story reads no output of either, and a trial merge judges the shared files.

Figures:

- Forecast 1h45m, lowered from `flai forecast`'s 2h15m at size 59 (3 criteria, 56 touches). S-0969, which built the waiver over the same files, took 1h32m of agent work. Here many touches are one sentence, or a copy of a file already counted. Delivery is flai's date less those 30m.
- Cost of delay 75 USD a week, as `flai cod` works it out from the operator's 30m of time lost per cycle at `planning.hour_rate` 150. It stands unadjusted.
- 2026-12-29T08:15:56Z: moved to validate: approved by alex at 2026-12-29T08:11:20Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2026-12-29T08:15:57Z: moved to in-progress: state job S-1070-20261229T081557Z on entering validate: the rebase stopped on conflicts in design/system/flaiover-dashboard.md, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/review.ts: the rebase of story/S-1070 onto main stopped on conflicts in design/system/flaiover-dashboard.md, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/review.ts, which still waits in the worktree: a rebase of story/S-1070 was already in progress in /home/alex/git/bytepunx/system-flow/.flai-cache/worktrees/S-1070, which flai left as it found it; its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1070.state.log
- 2026-12-29T18:42:18Z: moved to in-progress: All source related to the story must be committed and the tests must pass
- 2026-12-29T21:28:29Z: moved to validate: approved by orchestrator at 2026-12-29T21:27:45Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: e4a6ba93e7291af468150a0108e9216112c620e9
- Lane: S-1070-20261229T212830Z
- Enqueued verified: f56a5fcb8fe90b102602987f5ff768b1798cfe2e
- At: 2026-12-29T21:29:50Z

Verdict: pass. All three criteria are met at f56a5fcb8fe9, whose close-out passed every step.

- 1: flai/internal/workitem/waivers.go, flai/internal/workitem/rules.go, flai/internal/preview/accept.go, flai/internal/preview/orchestrator.go, flai/internal/mergequeue/eligible.go, flai/internal/check/check_items.go, flaiover/src/lib/review.ts, flaiover/src/lib/components/Review.svelte
- 2: flai/cmd/accept_waived_test.go, flai/internal/workitem/rules.go, flai/internal/preview/accept.go, flai/internal/mergequeue/eligible.go, flai/internal/check/check_items.go
- 3: flai/cmd/accept_waived_test.go, flai/internal/workitem/waivers.go, flai/internal/workitem/rules.go, flai/internal/preview/accept.go, flai/internal/preview/orchestrator.go, flai/internal/mergequeue/eligible.go
