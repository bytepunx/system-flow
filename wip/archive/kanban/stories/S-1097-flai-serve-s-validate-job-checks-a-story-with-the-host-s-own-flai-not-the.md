---
id: S-1097
type: story
nature: remediation
title: flai serve's validate job checks a story with the host's own flai, not the manifest's flai.command, so a host behind the tree fails every story ticked with evidence
status: done
owner: alex
created: 2026-12-30T12:33:01Z
updated: 2026-12-30T15:45:38Z
transitions:
  - to: ready
    at: 2026-12-30T13:16:16Z
    by: alex
  - to: in-progress
    at: 2026-12-30T13:49:04Z
    by: agent-S-1097
  - to: review
    at: 2026-12-30T14:51:40Z
    by: agent-S-1097
  - to: validate
    at: 2026-12-30T15:33:03Z
    by: flai
  - to: done
    at: 2026-12-30T15:45:38Z
    by: alex
blocked:
  - from: 2026-12-30T13:49:05Z
    until: 2026-12-30T14:38:06Z
    reason: awaiting the operator on TH-1775
tags: [cli]
topics: [workflow, acceptance]
touches: [design/adrs/README.md, flai/internal/manifest/flai_command.go, flai/internal/manifest/flai_command_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_flai_test.go, design/system/flai-cli.md, design/system/workflow.md, design/system/workflow-agents.md, design/system/project-manifest.md, docs/operators/settings.md, design/issues/I-0575-flai-serve-s-validate-job-checks-a-story-with-the-host-s-own-flai-not-the.md, design/issues/I-0574-the-validating-lane-s-state-job-checks-a-story-with-flai-serve-s-own-flai-older.md, design/issues/summary.md, design/adrs/0419-when-the-manifest-in-a-story-s-worktree-names-flai-command-the-state-job-runs.md, flai/internal/manifest/manifest.go, design/issues/I-0608-a-close-out-job-hands-the-worktree-s-flai-and-its-tests-flai-serve-s-flai.md]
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
  seconds: 2400
  priced_by: harness
  empty_wakes: 1
  turns:
    - day: 2026-12-30
      ceremony: 1
      test_runs: 2
      work: 52
  subagents:
    - type: verifier
      runs: 2
      calls: 17
      cost: 0.9219
      last: 2026-12-30T14:11:10Z
  models:
    - model: claude-opus-5-6
      input: 8944
      output: 50362
      cache_read: 10326088
      cache_write: 543394
      cost: 7.4554
    - model: claude-sonnet-5-6
      input: 40
      output: 23038
      cache_read: 1396897
      cache_write: 220720
      cost: 0.9219
  strategic:
    - kind: planner
      seconds: 295
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 44
          output: 30888
          cache_read: 5808540
          cache_write: 344393
          cost: 4.5348
    - kind: orchestrator
      seconds: 324
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 51
          output: 275
          cache_read: 1969159
          cache_write: 365534
          cost: 2.9631
        - model: claude-sonnet-5-6
          input: 18
          output: 137
          cache_read: 505919
          cache_write: 106461
          cost: 0.3251
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h
    by: flai
    at: 2026-12-30T12:33:01Z
  value: 150
  by: planner-S-1097
  at: 2026-12-30T13:13:29Z
forecast:
  duration: 1h9m
  delivery: 2026-12-30T16:20:00Z
  basis: "Its own forecast of 1h9m; 2nd in the pull order with an in-progress limit of 4, behind S-1054, S-1091, S-1094, S-1095 and S-1092."
  by: flai
  at: 2026-12-30T13:17:52Z
finalized:
  by: alex
  at: 2026-12-30T13:16:09Z
evidence:
  - criterion: The cause I-0575 describes no longer occurs, with a test that reproduces it where one fits
    commit: 3e1a6da00fb82d1c1cfbc5b8e4677d4dac756b56
    files: [flai/internal/serve/statejob.go, flai/internal/manifest/flai_command.go, flai/internal/serve/statejob_flai_test.go]
    test: "TestAStateJobRunsTheFlaiItsWorktreesManifestNames, which fails with main's statejob.go and passes with the change; close-out S-1097-20261230T143838Z passed"
    by: agent-S-1097
    at: 2026-12-30T14:51:21Z
  - criterion: "I-0575 is closed with `flai issue close I-0575 --reason` saying what fixed it"
    commit: 46c3d74b6c05f8a57e7397a80c216bead0c8f2f3
    files: [design/issues/I-0575-flai-serve-s-validate-job-checks-a-story-with-the-host-s-own-flai-not-the.md, design/issues/summary.md]
    test: "I-0575 is closed with its reason, naming ADR-0419 and the test; flai check --strict passed in close-out S-1097-20261230T143838Z"
    by: agent-S-1097
    at: 2026-12-30T14:51:21Z
---
# S-1097 flai serve's validate job checks a story with the host's own flai, not the manifest's flai.command, so a host behind the tree fails every story ticked with evidence

## Goal

This story remediates [I-0575](../../../design/issues/I-0575-flai-serve-s-validate-job-checks-a-story-with-the-host-s-own-flai-not-the.md), "flai serve's validate job checks a story with the host's own flai, not the manifest's flai.command, so a host behind the tree fails every story ticked with evidence", which the analysis in [2026-12-30-all.md](../../../design/analysis/2026-12-30-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0575 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0575 is closed with `flai issue close I-0575 --reason` saying what fixed it

## Tasks
- T-4734 The state job runs a story's flai verify with the flai.command its worktree's manifest names, by an ADR
- T-4735 The design and the settings index say which flai a state job runs
- T-4736 I-0575 is closed with what fixed it, and I-0574, its duplicate, with it

## Notes

The analyzer found I-0575: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0575. time_lost_per_cycle 1h carried over from I-0575's Impact section. Its Impact time_lost_per_cycle was taken rather than the 1h derived from its cost and count.

### Planning

Planned by planner-S-1097 on 2026-12-30. The plan is summarised on TH-1775, which asks the operator to confirm the solution.

The cause, read in the code. `runSuite` in `flai/internal/serve/statejob.go` runs `flai verify` with flai serve's own executable. The close-out runs the worktree's script, so the tree's flai. The two disagree whenever the host is behind a format main has gained.

The proposed solution: when the worktree's manifest names `flai.command`, the state job runs that command's `flai verify` there, as ADR-0201 has task done's check do. The key is read without `manifest.Load`, which refuses a manifest whose `flai.minimum` is above the running flai.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `flai/internal/serve/statejob.go` | Goal: the state job's suite step. |
| `flai/internal/serve/statejob_flai_test.go` | Layout: a new test file, since `statejob_test.go` is long and other stories change it. |
| `flai/internal/manifest/flai_command.go` and its test | Layout: new files for the reader of the key. |
| `design/adrs/README.md` | Design: the index row of the ADR that refines ADR-0201 and ADR-0312. The ADR's own file has no number yet. |
| `design/system/flai-cli.md`, `workflow.md`, `workflow-agents.md` | Design: each says which flai a state job runs, or how. |
| `design/system/project-manifest.md`, `docs/operators/settings.md` | Design: the two descriptions of `flai.command`. |
| I-0575's file and `design/issues/summary.md` | Criterion 2. |
| I-0574's file | Design: the same fault recorded for S-1057, with no story of its own. |

Left out, with why:

- `resolvejob.go`, `verifyjob.go`, `closeout.go`, and `kluster.go`, co-change 27% to 36%: the rebase runs no check, the close-out runs the worktree's script, and the cluster's steps run no flai.
- `verifyjob_container.go`: a container story's suites run with the image's flai, as its close-out did.
- `lane_land.go` and `flai/cmd/accept.go`: the landing runs no `flai check` of its own.
- `flai/internal/mergequeue/preflight.go`: it already checks main again with `flai.command` (ADR-0311).
- `docs/users/flai.md` and `docs/users/flai-reference.md`, co-change 22% and 11%: no command or flag changes, and neither says which flai a state job runs.

Forecast 1h9m: flai's figure, unchanged. S-0495, which gave task done the same key, took 24m from in-progress to review. S-1073, a remediation in the same package, took 1h28m of agent time. The figure lies between them.

Cost of delay 150 USD a week: flai's figure, unchanged. The 1h a cycle holds: I-0575's first instance and I-0574 are two occurrences at 30m each. The second instance of I-0575 is the analyzer's count of the same morning and adds none.

No `after`: the story reads no other open story's output.
- 2026-12-30T15:33:03Z: moved to validate: approved by alex at 2026-12-30T14:51:59Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
