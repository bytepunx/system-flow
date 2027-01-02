---
id: S-1144
type: story
nature: remediation
title: The operator-text guards do not run when only a page, a refusal's source, or the shell list changes
status: done
owner: alex
created: 2027-01-01T15:21:21Z
updated: 2027-01-02T01:38:27Z
transitions:
  - to: ready
    at: 2027-01-01T15:27:47Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-01T16:51:48Z
    by: agent-S-1144
  - to: review
    at: 2027-01-02T01:11:53Z
    by: agent-S-1144
  - to: validate
    at: 2027-01-02T01:30:08Z
    by: flai
  - to: done
    at: 2027-01-02T01:38:27Z
    by: alex
blocked:
  - from: 2027-01-01T17:20:36Z
    until: 2027-01-02T00:57:11Z
    reason: awaiting the operator on TH-1852
tags: [flai, flaiover, tests]
topics: [testing, docs, flaiover]
touches: [system-flow.yaml, flai/internal/verify/select_test.go, flai/internal/verify/newcommits_test.go, flai/cmd/suites_e2e_test.go, design/system/devex.md, design/system/project-manifest.md, design/system/workflow.md, design/system/flaiover-dashboard.md, design/conventions/tooling.md, design/workflows/board.md, docs/operators/index.md, design/issues/I-0555-the-operator-text-guards-do-not-run-when-only-a-page-a-refusal-s-source-or-the.md, design/issues/summary.md]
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
  seconds: 1818
  priced_by: harness
  turns:
    - day: 2027-01-01
      work: 8
    - day: 2027-01-02
      test_runs: 3
      work: 25
  subagents:
    - type: general-purpose
      runs: 1
      calls: 4
      cost: 0.4344
      last: 2027-01-01T16:52:55Z
    - type: verifier
      runs: 3
      calls: 11
      cost: 0.7019
      last: 2027-01-02T01:11:17Z
  models:
    - model: claude-opus-5-6
      input: 1825
      output: 42970
      cache_read: 6347590
      cache_write: 775196
      cost: 8.0696
    - model: claude-sonnet-5-6
      input: 30
      output: 15233
      cache_read: 519885
      cache_write: 199001
      cost: 0.7019
  strategic:
    - kind: planner
      seconds: 264
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 44
          output: 26091
          cache_read: 3442450
          cache_write: 333802
          cost: 3.8809
    - kind: orchestrator
      seconds: 165
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 36
          output: 251
          cache_read: 1666046
          cache_write: 221318
          cost: 2.4177
cost_of_delay:
  inputs:
    time_lost_per_cycle: 36m
    by: flai
    at: 2027-01-01T15:21:21Z
  value: 90
  by: planner-S-1144
  at: 2027-01-01T15:26:11Z
forecast:
  duration: 30m
  delivery: 2027-01-01T17:20:00Z
  basis: "Its own forecast of 30m; 1st in the pull order with an in-progress limit of 2, behind S-1137."
  by: flai
  at: 2027-01-01T16:37:37Z
finalized:
  by: orchestrator
  at: 2027-01-01T15:27:08Z
evidence:
  - criterion: The cause I-0555 describes no longer occurs, with a test that reproduces it where one fits
    commit: 74ad1127dae04eb904b2b51604b716afccb134bf
    files: [system-flow.yaml, flai/internal/verify/select_test.go, flai/internal/verify/newcommits_test.go, flai/cmd/suites_e2e_test.go]
    test: TestRepositoryCloseOutRunsTheOperatorTextGuardWhenAFileItReadsChanges and TestRepositoryManifestRunsTheDashboardTextGuardWhenAFileItReadsChanges failed before the tiers were added and pass with them
    by: agent-S-1144
    at: 2027-01-02T01:11:49Z
  - criterion: "I-0555 is closed with `flai issue close I-0555 --reason` saying what fixed it"
    commit: 74ad1127dae04eb904b2b51604b716afccb134bf
    files: [design/issues/I-0555-the-operator-text-guards-do-not-run-when-only-a-page-a-refusal-s-source-or-the.md, design/issues/summary.md]
    test: "I-0555 is closed with a reason naming both tiers; the close-out's check step passed at the head"
    by: agent-S-1144
    at: 2027-01-02T01:11:49Z
---
# S-1144 The operator-text guards do not run when only a page, a refusal's source, or the shell list changes

## Goal

This story remediates [I-0555](../../../design/issues/I-0555-the-operator-text-guards-do-not-run-when-only-a-page-a-refusal-s-source-or-the.md), "The operator-text guards do not run when only a page, a refusal's source, or the shell list changes". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0555 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0555 is closed with `flai issue close I-0555 --reason` saying what fixed it

## Tasks
- T-4950 Two test tiers run the operator-text guards when a file they read changes, with tests that reproduce I-0555
- T-4951 The design, the tooling convention, and the operators guide name the two guard tiers, and I-0555 is closed with what fixed it

## Notes

Cost of delay inputs set by flai from I-0555. time_lost_per_cycle 36m: 18m per occurrence × 2 occurrences ÷ 1 cycle of 168h (first reported 2026-12-25T08:17:32Z, 7.3 days before this story).

### Planning

**Proposed solution.** Two small test tiers in `system-flow.yaml` run the guards by name when a file they read changes: `operator-text` for `flai/internal/serve/operator_text_test.go`, and `no-host-commands` for `flaiover/src/lib/no-host-commands.test.ts`. The first instance of I-0555 suggests this, `design-routes` and `source-size` already work this way, and the operator confirmed `source-size` for the same kind of gap (D-0842, TH-1787). The guards themselves do not change. The plan is on TH-1849.

**What each tier closes.**

- `operator-text`: no close-out runs the Go guard for a change outside `flai/internal/serve`, so S-1139 was sent back by the validating lane (TH-1848).
- `no-host-commands`: a close-out already runs the whole `flaiover` tier for a changed page, so there the gain is in `flai test`. For a change to the shell list or the flai reference alone, nothing runs either guard before main, in the close-out or in the lane, since neither file selects `flaiover` or `integration`.

**Touches.** The story declared none.

- Issue: `system-flow.yaml`, where the tiers go, I-0555's file, and `design/issues/summary.md`, which flai writes when the issue closes.
- Code layout: `flai/internal/verify/select_test.go`, `flai/internal/verify/newcommits_test.go`, and `flai/cmd/suites_e2e_test.go`, which hold this repository's tiers to its manifest.
- Co-change, with S-1106's two document commits: `design/system/devex.md`, `design/system/project-manifest.md`, `design/system/workflow.md`, `design/conventions/tooling.md`, `design/workflows/board.md`, and `docs/operators/index.md`, which list the tiers.
- Design: `design/system/flaiover-dashboard.md`, whose section "The guard (S-1047)" describes both tests.
- Left out of what co-change lists: flai's own verify code, `docs/users/flai.md`, `design/system/flai-cli.md`, and `template/`, since no command and no template file changes.

**Forecast: 30m**, lowered from flai's 42m. Four stories that each added or widened one test tier took 14m (S-1106), 25m (S-0592), 33m (S-0644), and 41m (S-0979) of agent time. S-1106, the nearest, has as many touches and ran on the same model. This one adds two tiers, so it stands at about the middle of the four, not at the least. The delivery is flai's, moved earlier to match.

**Cost of delay: 90 USD a week**, flai's figure, unchanged: 36m a week at 150 USD an hour. The second occurrence and the 18m average are on S-1139's branch, not yet on main, where I-0555 still counts one.

**After: none.** No story writes anything this one reads. S-1137, S-1138, and S-1139 are in progress and change some of the same documents, which a trial merge judges.
- 2027-01-02T01:30:08Z: moved to validate: approved by alex at 2027-01-02T01:13:35Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
