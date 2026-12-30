---
id: S-1095
type: story
nature: remediation
title: A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists
status: done
owner: alex
created: 2026-12-30T12:32:59Z
updated: 2026-12-30T14:32:32Z
transitions:
  - to: ready
    at: 2026-12-30T13:13:49Z
    by: alex
  - to: in-progress
    at: 2026-12-30T13:13:58Z
    by: agent-S-1095
  - to: review
    at: 2026-12-30T13:48:56Z
    by: agent-S-1095
  - to: validate
    at: 2026-12-30T13:54:10Z
    by: flai
  - to: in-progress
    at: 2026-12-30T14:01:58Z
    by: flai
  - to: review
    at: 2026-12-30T14:17:53Z
    by: agent-S-1095
  - to: validate
    at: 2026-12-30T14:21:45Z
    by: flai
  - to: done
    at: 2026-12-30T14:32:32Z
    by: orchestrator
blocked:
  - from: 2026-12-30T13:14:01Z
    until: 2026-12-30T13:15:49Z
    reason: awaiting the operator on TH-1773
tags: [cli]
topics: [template, git]
touches: [flai/internal/storygit/projectmain.go, flai/internal/storygit/projectmain_test.go, flai/internal/upgrade/session.go, flai/internal/upgrade/session_test.go, flai/internal/upgrade/finish.go, flai/internal/upgrade/finish_test.go, flai/cmd/upgrade_session.go, flai/cmd/upgrade_session_test.go, docs/users/flai-reference.md, design/system/template.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/runbooks/migrate.md, design/issues/I-0510-a-template-upgrade-session-cuts-its-branch-from-the-main-checkout-s-head-not.md, design/issues/summary.md, design/adrs/0418-a-template-upgrade-session-starts-and-finishes-only-on-the-project-s-main.md, design/adrs/README.md, design/system/flaiover-dashboard.md, docs/operators/index.md, design/issues/I-0605-flai-issue-new-and-bump-write-an-instance-whose-markdown-the-project-s-lint.md, design/issues/I-0603-flai-s-markdown-lint-reads-a-root-markdownlint-cli2-yaml-with-no-config-key-in.md, design/issues/I-0609-flai-guard-refuses-a-verifier-git-range-diff-which-delegation-md-and-the.md]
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
  seconds: 3061
  priced_by: harness
  turns:
    - day: 2026-12-30
      test_runs: 5
      work: 46
  subagents:
    - type: verifier
      runs: 4
      calls: 22
      cost: 1.1644
      last: 2026-12-30T14:06:49Z
  models:
    - model: claude-opus-5-6
      input: 1847
      output: 63057
      cache_read: 9106232
      cache_write: 583406
      cost: 7.7113
    - model: claude-sonnet-5-6
      input: 52
      output: 24736
      cache_read: 1365930
      cache_write: 312125
      cost: 1.1644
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
      seconds: 357
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 50
          output: 338
          cache_read: 1935761
          cache_write: 387050
          cost: 2.9425
        - model: claude-sonnet-5-6
          input: 32
          output: 215
          cache_read: 821505
          cache_write: 217740
          cost: 0.5491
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
evidence:
  - criterion: The cause I-0510 describes no longer occurs, with a test that reproduces it where one fits
    commit: 51f36679edba3b06ba1e0428066cadaf70acfc07
    files: [flai/internal/storygit/projectmain.go, flai/internal/upgrade/session.go, flai/internal/upgrade/finish.go, flai/cmd/upgrade_session.go, flai/internal/upgrade/session_test.go, flai/internal/upgrade/finish_test.go, flai/cmd/upgrade_session_test.go]
    test: "TestStartRefusesAMainCheckoutLeftOnTemplateUpgrade reproduces I-0510 with real git; TestFinishRefusesAMainCheckoutOffMain covers finish; the validate job's whole integration suite passed on 2026-12-30"
    by: agent-S-1095
    at: 2026-12-30T14:17:49Z
  - criterion: "I-0510 is closed with `flai issue close I-0510 --reason` saying what fixed it"
    commit: 51f36679edba3b06ba1e0428066cadaf70acfc07
    files: [design/issues/I-0510-a-template-upgrade-session-cuts-its-branch-from-the-main-checkout-s-head-not.md, design/issues/summary.md]
    test: "flai issue close I-0510 --reason; flai check --strict in the close-out"
    by: agent-S-1095
    at: 2026-12-30T14:17:49Z
---
# S-1095 A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists

## Goal

This story remediates [I-0510](../../../design/issues/I-0510-a-template-upgrade-session-cuts-its-branch-from-the-main-checkout-s-head-not.md), "A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists", which the analysis in [2026-12-21-all.md](../../../design/analysis/2026-12-21-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0510 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0510 is closed with `flai issue close I-0510 --reason` saying what fixed it

## Tasks
- T-4719 storygit names the project's main branch from origin's default or a local main or master, and says when the main checkout is not on it
- T-4720 flai upgrade start and finish refuse a main checkout off main, and start names a branch in the way of the upgrade's branch
- T-4721 The design and the guides say when a template upgrade refuses to start or finish, and how to put the main checkout right
- T-4722 I-0510 is closed with what fixed it
- T-4758 I-0603's text passes the markdown lint that stopped S-1095 in validate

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
- 2026-12-30T13:54:10Z: moved to validate: approved by orchestrator at 2026-12-30T13:52:36Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2026-12-30T14:01:58Z: moved to in-progress: state job S-1095-20261230T135412Z on entering validate: suite smoke failed: flai verify S-1095 --all --suite smoke exited 1: verify: S-1095 stopped at smoke (exit 1); its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1095.state.log
- 2026-12-30T14:21:45Z: moved to validate: approved by orchestrator at 2026-12-30T14:20:22Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 51f36679edba3b06ba1e0428066cadaf70acfc07
- Lane: S-1095-20261230T142147Z
- Enqueued verified: 51f36679edba3b06ba1e0428066cadaf70acfc07
- At: 2026-12-30T14:32:32Z

Verdict: pass, both criteria met, verified at 51f36679edba3b06ba1e0428066cadaf70acfc07

- 1: flai/internal/storygit/projectmain.go, flai/internal/storygit/projectmain_test.go, flai/internal/upgrade/session.go, flai/internal/upgrade/session_test.go, flai/internal/upgrade/finish.go, flai/internal/upgrade/finish_test.go, flai/cmd/upgrade_session.go, flai/cmd/upgrade_session_test.go
- 2: design/issues/I-0510-a-template-upgrade-session-cuts-its-branch-from-the-main-checkout-s-head-not.md, design/issues/summary.md
