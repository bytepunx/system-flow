---
id: S-1095
type: story
nature: remediation
title: A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists
status: backlog
owner: alex
created: 2026-12-30T12:32:59Z
updated: 2026-12-30T13:13:45Z
transitions: []
tags: [cli]
topics: [template, git]
touches: [flai/internal/storygit/projectmain.go, flai/internal/storygit/projectmain_test.go, flai/internal/upgrade/session.go, flai/internal/upgrade/session_test.go, flai/internal/upgrade/finish.go, flai/internal/upgrade/finish_test.go, flai/cmd/upgrade_session.go, flai/cmd/upgrade_session_test.go, docs/users/flai-reference.md, design/system/template.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/runbooks/migrate.md, design/issues/I-0510-a-template-upgrade-session-cuts-its-branch-from-the-main-checkout-s-head-not.md, design/issues/summary.md]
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
      seconds: 259
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 40
          output: 26048
          cache_read: 4398362
          cache_write: 271983
          cost: 3.5767
    - kind: orchestrator
      seconds: 90
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 14
          output: 80
          cache_read: 612095
          cache_write: 111487
          cost: 0.9145
    - kind: analyzer
      seconds: 63
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 9
          output: 5800
          cache_read: 662491
          cache_write: 27739
          cost: 0.8084
        - model: claude-haiku-5-5
          input: 26
          output: 8302
          cache_read: 1183320
          cache_write: 34193
          cost: 0.0658
cost_of_delay:
  inputs:
    time_lost_per_cycle: 49m
    by: flai
    at: 2026-12-30T12:32:59Z
  value: 82
  by: planner-S-1095
  at: 2026-12-30T12:58:35Z
forecast:
  duration: 1h19m
  delivery: 2026-12-31T02:01:00Z
  basis: "Its own forecast of 1h19m; 17th in the pull order with an in-progress limit of 4, behind S-1054, S-0241, S-1014, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1091, S-1092 and S-1094."
  by: flai
  at: 2026-12-30T13:00:03Z
finalized:
  by: alex
  at: 2026-12-30T13:13:45Z
---
# S-1095 A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists

## Goal

This story remediates [I-0510](../../../design/issues/I-0510-a-template-upgrade-session-cuts-its-branch-from-the-main-checkout-s-head-not.md), "A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists", which the analysis in [2026-12-21-all.md](../../../design/analysis/2026-12-21-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0510 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0510 is closed with `flai issue close I-0510 --reason` saying what fixed it

## Tasks
- T-4719 storygit names the project's main branch from origin's default or a local main or master, and says when the main checkout is not on it
- T-4720 flai upgrade start and finish refuse a main checkout off main, and start names a branch in the way of the upgrade's branch
- T-4721 The design and the guides say when a template upgrade refuses to start or finish, and how to put the main checkout right
- T-4722 I-0510 is closed with what fixed it

## Notes

The analyzer found I-0510: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0510. time_lost_per_cycle 49m: 23m per occurrence × 3 occurrences ÷ 1.4 cycles of 168h (first reported 2026-12-20T22:23:56Z, 9.6 days before this story).

Strategic usage carried over from I-0510: analyzer 1m3s, 0.8742 USD.

### Planning

Planned by planner-S-1095 on 2026-12-30. The plan is summarised on TH-1773, which asks the operator to confirm the solution.

The cause, read in the code. `upgrade.Start` cuts the branch from `git rev-parse HEAD` in the main checkout, and nothing checks which branch that is. flai has no record of the project's main branch: `storygit.MainBranch` answers whatever is checked out. `Start` looks only for the upgrade's own branch, so a branch `template-upgrade` surfaces as git's lock error.

The proposed solution:

1. `flai upgrade start` refuses a main checkout off main, and a branch in the way of `template-upgrade/v<to>`, naming each and the way out.
2. `flai upgrade finish` refuses off main too. It lands on whatever branch is checked out, which I-0510 does not name but is the same fault at the landing.
3. Main is the first that exists of origin's default branch, a local `main`, a local `master`, and the branch checked out.

It refuses rather than cuts from main's head, since the lock and the manifest are read from the main checkout and the finish merges there.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `flai/internal/upgrade/session.go`, `finish.go`, and their tests | Goal: the issue names the first, and the second holds the landing. |
| `flai/cmd/upgrade_session.go` and its test | Layout: the command, which reads the lock before `Start` runs. Its help states the refusals. |
| `flai/internal/storygit/projectmain.go` and its test | Layout: new files beside `MainBranch`, kept apart since some thirty files use that one. |
| `docs/users/flai-reference.md` | Co-change, 50%: `make flai-reference` writes the help into it. |
| `design/system/template.md`, `design/system/flai-cli.md` | Design: both say when start refuses. |
| `docs/users/flai.md`, `docs/operators/runbooks/migrate.md` | Design: the guide and the runbook on the session. |
| I-0510's file and `design/issues/summary.md` | Criterion 2. |

Left out, with why:

- `docs/operators/settings.md`, co-change 50%: it changes when a flag or a setting does, and none does here.
- `approve.go`, `resolve.go`, `blocks.go`, and their commands and tests, co-change 25% to 80%: they work on an open session, which this story does not change.
- `flaiover` and `flai/internal/hostapi/upgrade.go`: the host methods run the same commands and answer their refusal.
- The callers of `MainBranch`: an acceptance or a sync on a checkout off main is I-0490's, which S-1096 remediates.

Forecast 1h19m: flai's figure, unchanged. The 29 finished stories that touch the same two packages took 36m to 4h42m, median 1h22m.

Cost of delay 82 USD a week, adjusted from flai's 122.50. The input counts three occurrences, but the one of 2026-12-21T07:55:10Z is the analyzer confirming the fault in the code. Two occurrences of 23m over 1.4 cycles are 33m a week, at 150 USD an hour. The input stands as flai set it. The stories sent back in authstar are left out, since I-0490 counts them.

No `after`: the story reads no other open story's output.
