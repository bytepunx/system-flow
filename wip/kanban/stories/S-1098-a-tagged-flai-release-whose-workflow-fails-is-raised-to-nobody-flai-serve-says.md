---
id: S-1098
type: story
nature: improvement
title: "A tagged flai release whose workflow fails is raised to nobody: flai serve says only that the release is not published, and the host stays behind main"
status: ready
owner: alex
created: 2026-12-30T12:33:03Z
updated: 2026-12-30T15:12:09Z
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
blocked:
  - from: 2026-12-30T14:56:36Z
    until: 2026-12-30T15:05:59Z
    reason: awaiting the operator on TH-1776
tags: [cli]
topics: [release]
touches: [flai/internal/selfupgrade/workflowrun.go, flai/internal/selfupgrade/workflowrun_test.go, design/adrs/README.md, flai/internal/serve/releasewait.go, flai/internal/serve/releasewait_test.go, flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go, flai/internal/serve/serve.go, flai/cmd/serve.go, flai/cmd/serve_actions.go, flai/cmd/serve_actions_test.go, design/system/flai-cli.md, design/tech/ci.md, docs/operators/index.md, docs/operators/runbooks/backup.md, docs/users/flai.md, design/issues/I-0587-a-tagged-flai-release-whose-workflow-fails-is-raised-to-nobody-flai-serve-says.md, design/issues/summary.md, design/adrs/0421-flai-serve-tells-the-operator-on-one-thread-of-a-flai-release-still-unpublished.md]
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
  seconds: 434
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-30
      work: 11
  models:
    - model: claude-opus-5-6
      input: 28
      output: 98
      cache_read: 2075115
      cache_write: 331477
      cost: 1.9129
  strategic:
    - kind: planner
      seconds: 344
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 38
          output: 27277
          cache_read: 4537857
          cache_write: 307861
          cost: 3.9162
    - kind: orchestrator
      seconds: 86
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 15
          output: 90
          cache_read: 589765
          cache_write: 150731
          cost: 0.9384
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
  delivery: 2026-12-31T00:38:00Z
  basis: "Its own forecast of 1h15m; 9th in the pull order with an in-progress limit of 2, behind S-1054, S-1091, S-1092, S-1101, S-1099, S-1102, S-1096, S-0241, S-1103 and S-1014."
  by: flai
  at: 2026-12-30T15:12:09Z
finalized:
  by: alex
  at: 2026-12-30T14:55:45Z
---
# S-1098 A tagged flai release whose workflow fails is raised to nobody: flai serve says only that the release is not published, and the host stays behind main

## Goal

This story remediates [I-0587](../../../design/issues/I-0587-a-tagged-flai-release-whose-workflow-fails-is-raised-to-nobody-flai-serve-says.md), "A tagged flai release whose workflow fails is raised to nobody: flai serve says only that the release is not published, and the host stays behind main", which the analysis in [2026-12-30-all.md](../../../design/analysis/2026-12-30-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0587 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0587 is closed with `flai issue close I-0587 --reason` saying what fixed it

## Tasks
- T-4737 flai can read the GitHub workflow run of a flai release tag
- T-4738 flai serve tells the operator on one thread of a flai release still unpublished an hour after its tag, by an ADR
- T-4739 The design and the guides say what flai serve does about a flai release that is never published
- T-4740 I-0587 is closed with what fixed it

## Notes

The analyzer found I-0587: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0587. time_lost_per_cycle 1h carried over from I-0587's Impact section. Its Impact time_lost_per_cycle was taken rather than the 1h derived from its cost and count.

### Planning

Planned by planner-S-1098 on 2026-12-30. The plan is summarised on TH-1776, which asks the operator to confirm the solution.

The cause, read in the code. `mayAsk` and `isPublished` in `flai/internal/serve/upgrade.go` log at info that a release is not published, and look again each minute, for ever. ADR-0161 and ADR-0392 record that as a consequence.

The proposed solution: once a release has been found unpublished for an hour, `flai serve` opens one thread on `system-flow.yaml`, with the tag and its workflow run. The thread resolves itself once a release that covers it is published.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `flai/internal/serve/upgrade.go` and its test | Goal: the look that finds a release unpublished. |
| `flai/internal/serve/releasewait.go` and its test | Layout: new files for the wait and its thread, since `upgrade.go` is 704 lines. |
| `flai/internal/selfupgrade/workflowrun.go` and its test | Layout: new files beside `List`, whose repository, token, and retries the read uses. |
| `flai/internal/serve/serve.go`, `flai/cmd/serve.go`, `flai/cmd/serve_actions.go` and its test | Layout: `Options` and the wiring of the published lookup. Co-change 5% to 17% for all but `serve_actions.go`, which was a seed. |
| `design/adrs/README.md` | Design: the index row of the ADR that refines ADR-0161 and ADR-0392. The ADR's own file has no number yet. |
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

Forecast 1h15m: raised from flai's 43m. S-0990, in the same code with fewer rules, took 39m of agent time and S-0391 41m. This story adds a GitHub call, a record kept across restarts, and the life of a thread. S-1033, 1h33m, spanned more packages. The delivery is flai's 01:38Z moved by the same 32 minutes.

Cost of delay 150 USD a week: flai's figure, unchanged. The 1h a cycle holds: one instance in the week, in which the host stayed behind for four days. I-0558, the failure behind it, is closed, so the figure rests on another release failing.

No `after`: the story reads no other open story's output.
