---
id: S-1101
type: story
nature: improvement
title: flai serve's review state job rebases a story's branch before its cluster steps, and kluster.AtHead counts no deploy whose commit the rebase took out of the head's history, so a main commit that changes only wip/ redeploys the namespace in place
status: done
owner: alex
created: 2026-12-30T12:33:07Z
updated: 2026-12-31T05:38:07Z
transitions:
  - to: ready
    at: 2026-12-30T14:56:17Z
    by: alex
  - to: in-progress
    at: 2026-12-30T16:52:04Z
    by: agent-S-1101
  - to: review
    at: 2026-12-31T04:31:42Z
    by: agent-S-1101
  - to: validate
    at: 2026-12-31T04:47:53Z
    by: flai
  - to: in-progress
    at: 2026-12-31T04:52:50Z
    by: flai
  - to: review
    at: 2026-12-31T05:04:28Z
    by: agent-S-1101
  - to: validate
    at: 2026-12-31T05:29:54Z
    by: flai
  - to: done
    at: 2026-12-31T05:38:07Z
    by: orchestrator
blocked:
  - from: 2026-12-30T16:52:06Z
    until: 2026-12-31T04:29:14Z
    reason: awaiting the operator on TH-1779
  - from: 2026-12-31T04:29:42Z
    until: 2026-12-31T04:30:49Z
    reason: awaiting the operator on TH-1779
tags: [cli]
topics: [kluster, deployment]
touches: [design/adrs/README.md, flai/internal/kluster/evidence.go, flai/internal/kluster/evidence_test.go, flai/internal/kluster/evidence_git_test.go, flai/internal/kluster/deploy_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/kluster_test.go, flai/cmd/verify_test.go, design/system/kluster.md, docs/users/flai.md, docs/operators/index.md, design/issues/I-0528-flai-serve-s-review-state-job-rebases-a-story-s-branch-before-its-cluster-steps.md, design/issues/summary.md, design/adrs/0423-a-kluster-namespace-s-record-is-at-a-story-s-head-when-no-path-outside-the.md, flai/internal/serve/kluster.go, design/system/flai-cli.md, design/system/flaiover-dashboard.md, flai/internal/kluster/deploy.go, flai/internal/serve/kluster_env.go, flaiover/src/lib/review.test.ts, flaiover/src/lib/review.ts, docs/users/flaiover.md, flai/internal/serve/kluster_tried.go, design/issues/I-0598-the-close-out-runs-testnosourcefileisover2000lines-only-when-the-branch-changes.md]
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
  seconds: 3405
  priced_by: harness
  turns:
    - day: 2026-12-30
      test_runs: 9
      work: 44
    - day: 2026-12-31
      test_runs: 1
      work: 18
  subagents:
    - type: verifier
      runs: 4
      calls: 30
      cost: 1.5349
      last: 2026-12-31T04:56:55Z
  models:
    - model: claude-opus-5-6
      input: 1897
      output: 78986
      cache_read: 16632580
      cache_write: 887329
      cost: 12.0125
    - model: claude-sonnet-5-6
      input: 70
      output: 36075
      cache_read: 2126444
      cache_write: 384550
      cost: 1.5349
  strategic:
    - kind: planner
      seconds: 196
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 28
          output: 19365
          cache_read: 2997473
          cache_write: 289280
          cost: 3.3011
    - kind: orchestrator
      seconds: 695
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 82
          output: 599
          cache_read: 3058958
          cache_write: 623629
          cost: 4.6769
        - model: claude-sonnet-5-6
          input: 56
          output: 305
          cache_read: 2781615
          cache_write: 337211
          cost: 1.6491
cost_of_delay:
  inputs:
    time_lost_per_cycle: 33m
    by: flai
    at: 2026-12-30T12:33:07Z
  value: 82.5
  by: planner-S-1101
  at: 2026-12-30T13:33:40Z
forecast:
  duration: 50m
  delivery: 2026-12-30T18:49:00Z
  basis: "Its own forecast of 50m; 2nd in the pull order with an in-progress limit of 2, behind S-1092 and S-1098."
  by: flai
  at: 2026-12-30T16:51:45Z
finalized:
  by: alex
  at: 2026-12-30T14:55:55Z
evidence:
  - criterion: The cause I-0528 describes no longer occurs, with a test that reproduces it where one fits
    commit: 2b7a49f99e91f7281089cfb8423330526138ef42
    files: [flai/internal/kluster/evidence.go, flai/internal/kluster/evidence_test.go, flai/internal/kluster/evidence_git_test.go, flai/internal/serve/statejob.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_tried.go, flai/internal/serve/statejob_test.go, flai/internal/serve/kluster_test.go]
    test: TestAStateJobsRebaseOverOnlyWipDeploysNothingAgain and TestAStoryRebasedOverOnlyWipIsNotDeployedAgain, which fail with main's evidence.go, and TestAtHeadAfterARealRebase with real git
    by: agent-S-1101
    at: 2026-12-31T05:04:17Z
  - criterion: "I-0528 is closed with `flai issue close I-0528 --reason` saying what fixed it"
    commit: 2b7a49f99e91f7281089cfb8423330526138ef42
    files: [design/issues/I-0528-flai-serve-s-review-state-job-rebases-a-story-s-branch-before-its-cluster-steps.md, design/issues/summary.md]
    test: "flai check --strict in the close-out at this commit; the issue's status is closed, its reason names ADR-0423 and the tests"
    by: agent-S-1101
    at: 2026-12-31T05:04:17Z
---
# S-1101 flai serve's review state job rebases a story's branch before its cluster steps, and kluster.AtHead counts no deploy whose commit the rebase took out of the head's history, so a main commit that changes only wip/ redeploys the namespace in place

## Goal

This story remediates [I-0528](../../../design/issues/I-0528-flai-serve-s-review-state-job-rebases-a-story-s-branch-before-its-cluster-steps.md), "flai serve's review state job rebases a story's branch before its cluster steps, and kluster.AtHead counts no deploy whose commit the rebase took out of the head's history, so a main commit that changes only wip/ redeploys the namespace in place". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0528 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0528 is closed with `flai issue close I-0528 --reason` saying what fixed it

## Tasks
- T-4749 kluster.AtHead judges a record by what differs between its commit's tree and the head's, whatever their history, by an ADR
- T-4750 The design and the guides say a rebase that changes only design, docs, and wip leaves a namespace at the head
- T-4751 I-0528 is closed with what fixed it

## Notes

Cost of delay inputs set by flai from I-0528. time_lost_per_cycle 33m: 33m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-24T06:06:25Z, 6.3 days before this story; under one cycle counts as one).

### Planning

Planned by planner-S-1101 on 2026-12-30. The plan is summarised on TH-1779, which asks the operator to confirm the solution.

The cause, read in the code. `AtHead` in `flai/internal/kluster/evidence.go` asks git whether the deployed commit is an ancestor of the head before it diffs anything. After a rebase it never is, so the namespace is deployed again whatever main changed.

The proposed solution: judge by the diff between the two trees alone, by an ADR that refines ADR-0292 §3. A commit git no longer has is not at the head.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `flai/internal/kluster/evidence.go` and `evidence_test.go` | Goal: `AtHead` and its tests. |
| `flai/internal/kluster/evidence_git_test.go` | Layout: a new file for the test that rebases with real git. |
| `flai/internal/kluster/deploy_test.go`, `flai/cmd/verify_test.go` | Layout: both expect the words of the ancestor check, which goes. |
| `flai/internal/serve/kluster_test.go` | Goal: the test that reproduces I-0528 in the kluster pass. |
| `flai/internal/serve/statejob.go` and `statejob_test.go` | Layout: `movedOff` rests on the old rule (ADR-0358 §3). |
| `design/adrs/README.md` | Design: the index row of the ADR. The ADR's own file has no number yet. |
| `design/system/kluster.md`, `docs/users/flai.md`, `docs/operators/index.md` | Design: each says when a namespace is deployed again or stands at the head. |
| I-0528's file and `design/issues/summary.md` | Criterion 2. |

Left out, with why:

- `flai/internal/kluster/deploy.go`, `flai/internal/serve/kluster.go`, `kluster_env.go`, and `flai/internal/preview/orchestrator.go`: they call `AtHead`, or a function that does, and take its answer as it is.
- `flaiover/src/lib/review.ts`: its words, "followed only by changes under design, docs, and wip", stay true.
- `design/system/flai-cli.md`, co-change 23%, and `docs/users/flai-reference.md`, 8%: no command or flag changes, and neither gives the rule.

Forecast 50m, raised from flai's 35m. S-0835, the nearest earlier fix to the same rule and packages, took 53m of agent time. Its forecast was 50m.

Cost of delay 82.50 USD a week: flai's figure, unchanged. I-0528 counts one occurrence, though its instance describes three in authstar, so the figure may be low. The inputs are left as they are.

No `after`: the story reads no other open story's output. S-1097 changes `statejob.go` too, in another function, which a trial merge judges.
- 2026-12-31T04:47:53Z: moved to validate: approved by alex at 2026-12-31T04:32:29Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2026-12-31T04:52:50Z: moved to in-progress: state job S-1101-20261231T044754Z on entering validate: suite integration failed: scripts/flai.sh verify S-1101 --all --suite integration exited 1: verify: S-1101 stopped at integration (exit 1); its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1101.state.log
- 2026-12-31T05:29:54Z: moved to validate: approved by orchestrator at 2026-12-31T05:28:09Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 8e5ca4a934d01a600114691564ba52c84193bc07
- Lane: S-1101-20261231T052955Z
- Enqueued verified: bad9b135a9389565102891a07905aa47f0147782
- At: 2026-12-31T05:38:07Z

Verdict: both criteria are met at bad9b135a9389565102891a07905aa47f0147782; no finding holds the story. The integration and smoke suites are left to the validating lane.

- 1: flai/internal/kluster/evidence.go, flai/internal/kluster/evidence_test.go, flai/internal/kluster/evidence_git_test.go, flai/internal/kluster/deploy_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_tried.go, flai/internal/serve/kluster_test.go
- 2: design/issues/I-0528-flai-serve-s-review-state-job-rebases-a-story-s-branch-before-its-cluster-steps.md, design/issues/summary.md
