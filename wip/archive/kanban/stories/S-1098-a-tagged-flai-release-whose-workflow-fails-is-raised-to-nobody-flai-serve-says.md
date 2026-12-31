---
id: S-1098
type: story
nature: improvement
title: "A tagged flai release whose workflow fails is raised to nobody: flai serve says only that the release is not published, and the host stays behind main"
status: done
owner: alex
created: 2026-12-30T12:33:03Z
updated: 2026-12-31T05:14:17Z
transitions:
  - to: ready
    at: 2026-12-30T14:56:08Z
    by: alex
  - to: in-progress
    at: 2026-12-30T14:56:31Z
    by: agent-S-1098
  - to: ready
    at: 2026-12-30T15:05:48Z
    by: alex
  - to: in-progress
    at: 2026-12-31T04:38:43Z
    by: agent-S-1098
  - to: review
    at: 2026-12-31T04:59:41Z
    by: agent-S-1098
  - to: validate
    at: 2026-12-31T05:03:44Z
    by: flai
  - to: done
    at: 2026-12-31T05:14:17Z
    by: alex
blocked:
  - from: 2026-12-30T14:56:36Z
    until: 2026-12-30T15:05:59Z
    reason: awaiting the operator on TH-1776
  - from: 2026-12-31T04:38:45Z
    until: 2026-12-31T04:40:07Z
    reason: awaiting the operator on TH-1776
tags: [cli]
topics: [release]
touches: [flai/internal/selfupgrade/workflowrun.go, flai/internal/selfupgrade/workflowrun_test.go, design/adrs/README.md, flai/internal/serve/releasewait.go, flai/internal/serve/releasewait_test.go, flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go, flai/internal/serve/serve.go, flai/cmd/serve.go, flai/cmd/serve_actions.go, flai/cmd/serve_actions_test.go, design/system/flai-cli.md, design/tech/ci.md, docs/operators/index.md, docs/operators/runbooks/backup.md, docs/users/flai.md, design/issues/I-0587-a-tagged-flai-release-whose-workflow-fails-is-raised-to-nobody-flai-serve-says.md, design/issues/summary.md, design/adrs/0421-flai-serve-tells-the-operator-on-one-thread-of-a-flai-release-still-unpublished.md, docs/operators/settings.md]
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
  seconds: 3247
  priced_by: harness
  turns:
    - day: 2026-12-30
      test_runs: 3
      work: 23
    - day: 2026-12-31
      ceremony: 1
      test_runs: 1
      work: 17
  subagents:
    - type: verifier
      runs: 2
      calls: 13
      cost: 0.9712
      last: 2026-12-31T04:54:21Z
  models:
    - model: claude-opus-5-6
      input: 2081
      output: 87250
      cache_read: 10165549
      cache_write: 831420
      cost: 10.4378
    - model: claude-sonnet-5-6
      input: 30
      output: 25600
      cache_read: 1013386
      cache_write: 245503
      cost: 0.9712
  strategic:
    - kind: planner
      seconds: 469
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 66
          output: 41321
          cache_read: 5682293
          cache_write: 430668
          cost: 5.4085
    - kind: orchestrator
      seconds: 295
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 41
          output: 340
          cache_read: 2004598
          cache_write: 268675
          cost: 2.8907
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h
    by: flai
    at: 2026-12-30T12:33:03Z
  value: 150
  by: planner-S-1098
  at: 2026-12-30T13:17:49Z
forecast:
  duration: 1h15m
  delivery: 2026-12-31T06:11:00Z
  basis: "Its own forecast of 1h15m; 1st in the pull order with an in-progress limit of 2, behind S-1099."
  by: flai
  at: 2026-12-31T04:38:27Z
finalized:
  by: alex
  at: 2026-12-30T14:55:45Z
evidence:
  - criterion: The cause I-0587 describes no longer occurs, with a test that reproduces it where one fits
    commit: c98c3970a41bf5a8048ab9985278734f8e3672fb
    files: [flai/internal/serve/releasewait.go, flai/internal/serve/releasewait_test.go, flai/internal/serve/upgrade.go, flai/internal/selfupgrade/workflowrun.go]
    test: TestAReleaseNeverPublishedIsRaisedToTheOperator, with auto-upgrade on and off, in the passing close-out
    by: agent-S-1098
    at: 2026-12-31T04:59:35Z
  - criterion: "I-0587 is closed with `flai issue close I-0587 --reason` saying what fixed it"
    commit: c98c3970a41bf5a8048ab9985278734f8e3672fb
    files: [design/issues/I-0587-a-tagged-flai-release-whose-workflow-fails-is-raised-to-nobody-flai-serve-says.md, design/issues/summary.md]
    test: "flai issue close I-0587 --reason names S-1098, ADR-0421, and the test; flai check in the passing close-out"
    by: agent-S-1098
    at: 2026-12-31T04:59:37Z
---
# S-1098 A tagged flai release whose workflow fails is raised to nobody: flai serve says only that the release is not published, and the host stays behind main

## Goal

This story remediates [I-0587](../../../design/issues/I-0587-a-tagged-flai-release-whose-workflow-fails-is-raised-to-nobody-flai-serve-says.md), "A tagged flai release whose workflow fails is raised to nobody: flai serve says only that the release is not published, and the host stays behind main", which the analysis in [2026-12-30-all.md](../../../design/analysis/2026-12-30-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0587 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0587 is closed with `flai issue close I-0587 --reason` saying what fixed it

## Tasks
- T-4737 flai can read the GitHub workflow run of a flai release tag
- T-4738 flai serve tells the operator on one thread of a flai release still unpublished an hour after its tag, by an ADR
- T-4739 The design and the guides say what flai serve does about a flai release that is never published
- T-4740 I-0587 is closed with what fixed it

## Notes

The analyzer found I-0587: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0587. time_lost_per_cycle 1h carried over from I-0587's Impact section. Its Impact time_lost_per_cycle was taken rather than the 1h derived from its cost and count.

### Planning

Planned by planner-S-1098 on 2026-12-30, and again on 2026-12-31 after alex confirmed the solution on TH-1776, with the orchestrator's two points.

The cause, read in the code. `mayAsk` and `isPublished` in `flai/internal/serve/upgrade.go` log at info that a release is not published, and look again each minute, for ever. ADR-0161 and ADR-0392 record that as a consequence.

The confirmed solution: once a release has been found unpublished for an hour, `flai serve` opens one thread on `system-flow.yaml`, with the tag and its workflow run. The thread resolves itself once a release that covers it is published.

Where the work stands on 2026-12-31:

- T-4737 and T-4738 are done and committed on `story/S-1098`. T-4739 and T-4740 are left, in one layer, and share no file.
- Both confirmed points are already in T-4738's code, read on the branch, so no task is added for them. A newer tag does not restart an older one's wait: `TestANewerTagKeepsTheOldersWaitAndAddsAnEntry`. The thread's title is not an upgrade thread's: `TestTheReleaseThreadsTitleIsNoUpgradeThreads`.
- ADR-0421 was left `proposed` until TH-1776 was answered. T-4739 now accepts it.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `flai/internal/serve/upgrade.go` and its test | Goal: the look that finds a release unpublished. |
| `flai/internal/serve/releasewait.go` and its test | Layout: new files for the wait and its thread, since `upgrade.go` is 704 lines. |
| `flai/internal/selfupgrade/workflowrun.go` and its test | Layout: new files beside `List`, whose repository, token, and retries the read uses. |
| `flai/internal/serve/serve.go`, `flai/cmd/serve.go`, `flai/cmd/serve_actions.go` and its test | Layout: `Options` and the wiring of the published lookup. Co-change 5% to 17% for all but `serve_actions.go`, which was a seed. |
| ADR-0421's file and `design/adrs/README.md` | Design: the ADR that refines ADR-0161 and ADR-0392, and its index row. The story's agent added the file once it had its number. |
| `design/system/flai-cli.md`, `docs/users/flai.md` | Design, and co-change 58% each: both describe the upgrade thread. |
| `docs/operators/index.md` | Design: "Keeping the host's flai current". |
| `docs/operators/runbooks/backup.md` | Design: it lists the files in the serve folder. |
| `design/tech/ci.md` | Design: it describes `release-flai.yml`, which flai then reads by its file name. |
| I-0587's file and `design/issues/summary.md` | Criterion 2. |

Left out, with why:

- `flai/internal/forge/`: its contract is a project's own forge under pull-request acceptance, and the releases are read without it.
- `flai/internal/release/outdated.go`: what it answers is enough, and stays as it is.
- `flai/internal/hostapi/writes_actions.go`: no host action's meaning changes.
- `docs/operators/settings.md` and `docs/users/flai-reference.md`, co-change 22% each: no setting, command, or flag changes.
- `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md`, co-change 27% and 23%: the thread shows as any thread does, with no new action.
- `.github/workflows/release-flai.yml`: the workflow stays as it is.

Forecast 1h15m: raised from flai's 45m. The story's run on 2026-12-30 took 32m for T-4737 and T-4738. About 43m is left for T-4739's five documents, two of them large, the ADR's acceptance, T-4740, the verifier, and the close-out. The delivery is flai's of 2026-12-31, 05:33Z, unchanged. It slips while the validating lane is full.

Cost of delay 150 USD a week: flai's figure, unchanged. The 1h a cycle holds: one instance in the week, in which the host stayed behind for four days. I-0558, the failure behind it, is closed, so the figure rests on another release failing.

No `after`: the story reads no other open story's output.
- 2026-12-31T05:03:44Z: moved to validate: approved by alex at 2026-12-31T05:02:26Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
