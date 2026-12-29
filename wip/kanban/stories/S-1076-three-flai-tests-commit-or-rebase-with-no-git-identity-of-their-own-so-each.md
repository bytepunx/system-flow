---
id: S-1076
type: story
nature: remediation
title: Three flai tests commit or rebase with no git identity of their own, so each flai release since 1.136.2 fails in CI and is never published
status: in-progress
owner: alex
created: 2026-12-29T00:44:50Z
updated: 2026-12-29T01:07:56Z
transitions:
  - to: ready
    at: 2026-12-29T00:52:43Z
    by: assistant-c-20261229T004012Z-350c21
  - to: in-progress
    at: 2026-12-29T01:07:56Z
    by: agent-S-1076
tags: [cli, ci]
topics: [testing, release]
touches: [flai/cmd/design_test.go, flai/cmd/design.go, flai/internal/serve/landsync_test.go, scripts/integration.sh, scripts/flai-test.sh, design/conventions/code-quality.md, template/root/design/conventions/code-quality.md, design/issues/I-0558-three-flai-tests-commit-or-rebase-with-no-git-identity-of-their-own-so-each.md, flai/internal/serve/landsync.go, flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go, design/system/flai-cli.md, docs/users/flai.md, scripts/no-git-identity.sh, scripts/no-git-identity-test.sh, scripts/test.sh, scripts/smoke.sh, scripts/README.md, system-flow.yaml, flai/internal/verify/select_test.go, design/system/workflow.md, template/CHANGELOG.md, docs/contributors/index.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 171
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 27
          output: 186
          cache_read: 987832
          cache_write: 168032
          cost: 1.3781
cost_of_delay:
  inputs:
    time_lost_per_cycle: 2h
    by: orchestrator
    at: 2026-12-29T00:48:26Z
  value: 300
  by: planner-S-1076
  at: 2026-12-29T00:49:42Z
forecast:
  duration: 1h9m
  delivery: 2026-12-29T02:11:00Z
  basis: "Its own forecast of 1h9m; 1st in the pull order with an in-progress limit of 4, behind S-1014, S-1056, S-1057 and S-1061."
  by: flai
  at: 2026-12-29T00:53:55Z
finalized:
  by: orchestrator
  at: 2026-12-29T00:52:33Z
---
# S-1076 Three flai tests commit or rebase with no git identity of their own, so each flai release since 1.136.2 fails in CI and is never published

## Goal

The `flai` and `release flai` workflows pass again, so that the next flai release is built and published. Both have failed at their Go tests on every publish since flai 1.136.2 (2026-12-24): `release flai` for the tags `flai/v1.136.2` to `flai/v1.136.6` (runs 51638655073, 52363980491, 52398362945, 52412295970, 52416642697), so GoReleaser was skipped each time and the newest published flai is still 1.136.1, and `flai` on main for the same publishes. This is [I-0558](../../../design/issues/I-0558-three-flai-tests-commit-or-rebase-with-no-git-identity-of-their-own-so-each.md).

Three tests commit or rebase in a scratch repository with no git identity of their own. They pass on a host whose `~/.gitconfig` names a user and fail on a CI runner, which has none:

- `TestALandingSyncsACleanIdleStoryInProgressItOverlapsOncePerHead` and `TestALandingLeavesADirtyOrBusyStoryInProgressAloneAndSaysWhy` (`flai/internal/serve/landsync_test.go`, S-1029, first released in 1.136.2). `landSyncLab` makes its commits through `runGit`, which passes `-c user.name` and `-c user.email`, but sets neither in the repository, so the rebase the lab's in-process `flai stream sync` runs has no committer. The sync stops, the notice says it stopped on conflicts in no path, and the branch is not on main's head.
- `TestDesignInitAutocommit` (`flai/cmd/design_test.go`, S-1045, first released in 1.136.3), sub-tests `token file and guidance` and `stylesheet`. `designGitProject` commits through `gitIn`, which sets the identity in the environment of its own git only, so the commit `flai design init --autocommit` makes fails with git's `Author identity unknown` and the command answers `committed false`.

All three fail the same way on this host with `GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null go test ./internal/serve/ -run TestALanding` and `... ./cmd/ -run TestDesignInitAutocommit`, which is how the cause was confirmed on 2026-12-29. No close-out caught them because the host's Go test tiers run with the operator's global git identity. I-0013 (S-0037) was the same defect in September; the tiers still let it back in.

## Acceptance criteria

- [ ] `TestALandingSyncsACleanIdleStoryInProgressItOverlapsOncePerHead`, `TestALandingLeavesADirtyOrBusyStoryInProgressAloneAndSaysWhy`, and `TestDesignInitAutocommit` pass with `GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null` set, each lab's repository carrying its own `user.name` and `user.email`.
- [ ] The whole Go test run CI makes, `go test -count=1 ./...` in `flai/`, passes with `GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null` set; every other test that fails only for want of a git identity is fixed in this story too, and the narrative names each.
- [ ] The host's Go test tiers that run git, those `scripts/flai-test.sh` and `scripts/integration.sh` run under `flai test` and a close-out, run with no global or system git identity, so that a test relying on the host's identity fails in the story's close-out, before it is accepted. A test proves it: with the guard in place, a commit in a scratch repository that sets no identity fails.
- [ ] The sync notice and the journal do not say a sync "stopped on conflicts in" no path when git stopped for another reason: either this story makes them give git's reason, or it records the wording as an issue of its own and says so in the narrative.
- [ ] `design/conventions/code-quality.md` and its template copy say a test that runs git sets its own identity in the repository it makes, and that the tiers run without the host's.
- [ ] I-0558 is closed, naming this story.

## Tasks
- T-4612 The two failing labs set git's identity in the repository they make, and the whole Go suite passes with no git identity on the host
- T-4613 The sync notice and the journal give git's reason when git stops a landing's sync with no path in conflict
- T-4614 The go-test, integration, and race tiers and make test run git with none of the host's identity, through one script
- T-4615 The code quality convention and the designs say a test that runs git sets its own identity and the tiers run without the host's, and I-0558 is closed

## Notes

Written by the operator's assistant on 2026-12-29 from the operator's request to analyze the build failures since flai 1.136.1.

Out of scope, each a separate cause:

- `system-flow check` fails on main at its smoke tier, on `flai check --strict` warnings in the repository itself (`issues.no-story`, `wip.after-hub`, `wip.overlap`, `narrative.state`). It failed before 1.136.1 as well, on every publish since at least 2026-12-21.
- `vulnerability scan` fails since 2026-12-28 on two high advisories in flaiover's dependencies; a story of its own covers it.

The releases 1.136.2 to 1.136.6 stay unpublished: a tag is never moved, so the fix reaches hosts with the release this story is part of.

### Planning

Planned by planner-S-1076 on 2026-12-29 against the code on main.

What the code does today:

- `goStopLab` in `flai/internal/serve/resolvejob_test.go` sets the identity in its repository. `landSyncLab` makes the same kind of repository without that step. T-4612 adds it there and in `designGitProject`.
- The `go-test` tier calls `go test` from `system-flow.yaml` itself, not from a script. `TestDesignInitAutocommit` runs under `-short`, so a guard in `integration.sh` alone would leave that tier open. T-4614 puts one script in front of all of them.
- `flai stream sync` already prints git's reason when git stops a rebase with no path in conflict (I-0272). Only the notice and the journal lose it, so T-4613 takes criterion 4's fix and not its issue.

Touches, where each came from:

| Touches | Source |
|---------|--------|
| `design_test.go`, `design.go`, `landsync_test.go`, `integration.sh`, `flai-test.sh`, both `code-quality.md`, I-0558's file | Declared |
| `landsync.go`, `notice.go`, `notice_test.go` | Criterion 4: where the two sentences are written |
| `scripts/no-git-identity.sh`, `scripts/no-git-identity-test.sh`, `scripts/smoke.sh` | Criterion 3: the guard, its test, and the tier that runs it. The two new names are the plan's |
| `scripts/test.sh`, `system-flow.yaml` | Layout: the other places the host runs these tests. `system-flow.yaml` is a co-change too (18%) |
| `flai/internal/verify/select_test.go` | Layout: it compares the `go-test` tier's whole command |
| `scripts/README.md` | Co-change (23%) |
| `flai-cli.md`, `workflow.md`, `docs/users/flai.md`, `docs/contributors/index.md` | Design: they describe the notice, the Go tiers, and the tools |
| `template/CHANGELOG.md`, `design/issues/summary.md` | Layout: a convention's change and an issue's close write them |

`flai/cmd/design.go` is declared, and no task expects to change it: the command's answer is right, and only its test lacks an identity.

Not taken:

- `design/conventions/tooling.md` (32%), `work-management.md`, `docs/operators/settings.md`, `docs/users/flai-reference.md`: no tier, setting, or command is added or renamed.
- `.github/workflows/flai.yml` and `release-flai.yml`: their Linux runners have no identity already.

No folder touch. No `after`: the story reads no other story's output. S-1065, in ready, changes both `code-quality.md` too, which a trial merge judges.

Figures:

- Forecast 1h9m, `flai forecast`'s own figure once the touches were written: size 30 (6 criteria, 24 touches). It stands unadjusted. S-0722, which changed the same tiers with 6 criteria and 20 touches, took 1h19m.
- Cost of delay 300 USD a week, as `flai cod` works it out from 2h of time lost per cycle at `planning.hour_rate` 150. The orchestrator set the input on TH-1684. It stands unadjusted.

Not known: whether other tests fail with no identity. The planner could not run the suite, and I-0558 names only these three. T-4612 runs it first.
