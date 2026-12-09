---
id: S-0914
type: story
nature: improvement
title: flai stream sync and the close-out do not reinstall a worktree's dependencies when a synced commit changes a package.json or lockfile, so a story fails another project's tier on a dependency it never touched
status: done
owner: alex
created: 2026-12-09T00:06:23Z
updated: 2026-12-09T17:27:48Z
transitions:
  - to: ready
    at: 2026-12-09T05:12:10Z
    by: alex
  - to: in-progress
    at: 2026-12-09T16:05:21Z
    by: agent-S-0914
  - to: review
    at: 2026-12-09T17:26:22Z
    by: agent-S-0914
  - to: done
    at: 2026-12-09T17:27:48Z
    by: orchestrator
tags: [flai]
topics: [git, dependencies]
touches: [design/adrs/README.md, flai/internal/verify/install.go, flai/internal/verify/install_test.go, flai/cmd/accept_install.go, flai/cmd/accept_install_test.go, flai/internal/storygit/sync.go, flai/internal/storygit/install.go, flai/internal/storygit/install_test.go, flai/cmd/stream.go, flai/cmd/stream_sync.go, flai/cmd/stream_sync_test.go, flai/internal/taskdone/taskdone.go, docs/users/flai-reference.md, design/system/project-manifest.md, docs/users/flai.md, docs/operators/settings.md, design/issues/I-0454-flai-stream-sync-and-the-close-out-do-not-reinstall-a-worktree-s-dependencies.md, design/issues/summary.md, design/adrs/0354-flai-stream-sync-and-flai-task-done-s-sync-run-a-sub-project-s-install-command.md, flai/cmd/accept.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4873
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 5
      test_runs: 1
      work: 102
  models:
    - model: claude-opus-5-5
      input: 414
      output: 84766
      cache_read: 38004081
      cache_write: 900123
      cost: 14.7918
  strategic:
    - kind: planner
      seconds: 9
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 9
          output: 527
          cache_read: 843570
          cache_write: 17021
          cost: 0.2585
    - kind: orchestrator
      seconds: 100
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 26
          output: 254
          cache_read: 1049056
          cache_write: 157849
          cost: 0.4079
        - model: claude-sonnet-5-5
          input: 6
          output: 64
          cache_read: 45201
          cache_write: 36092
          cost: 0.0685
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: flai
    at: 2026-12-09T00:06:23Z
  value: 12.5
  by: planner-S-0914
  at: 2026-12-09T05:08:50Z
forecast:
  duration: 1h
  delivery: 2026-12-09T17:13:00Z
  basis: "Its own forecast of 1h; 1st in the pull order with an in-progress limit of 3, behind S-0901, S-0911 and S-0913."
  by: flai
  at: 2026-12-09T15:47:36Z
finalized:
  by: alex
  at: 2026-12-09T05:12:00Z
---
# S-0914 flai stream sync and the close-out do not reinstall a worktree's dependencies when a synced commit changes a package.json or lockfile, so a story fails another project's tier on a dependency it never touched

## Goal

This story remediates [I-0454](../../../design/issues/I-0454-flai-stream-sync-and-the-close-out-do-not-reinstall-a-worktree-s-dependencies.md), "flai stream sync and the close-out do not reinstall a worktree's dependencies when a synced commit changes a package.json or lockfile, so a story fails another project's tier on a dependency it never touched". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0454 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0454 is closed with `flai issue close I-0454 --reason` saying what fixed it

## Tasks
- T-3882 Propose the fix for I-0454 from its instance and record it as an ADR refining ADR-0185
- T-3884 Move the sub-project install runner from cmd into the verify package so a sync can call it
- T-3886 flai stream sync and task done's sync run a sub-project's install in the worktree when the rebase brings in its install paths, with a test that reproduces I-0454
- T-3889 Say in the manifest design, the user guide, and the settings index that a sync installs a sub-project whose install paths main changed
- T-3893 Close I-0454 with what fixed it

## Notes

Cost of delay inputs set by flai from I-0454. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-08T23:37:57Z, 0 days before this story; under one cycle counts as one).

### Planning

The proposed fix extends [ADR-0185](../../../design/adrs/0185-flai-accept-runs-a-sub-project-s-install-command-in-the-main-checkout-when-the.md) from the acceptance to the sync. After a clean rebase, `flai stream sync` runs each sub-project's `projects[].install` command in the story's worktree when the rebase brought in a path its `install.paths` match. The paths are those between the old merge base and the commit the rebase was onto. A failed install warns and never stops the sync. `flai task done`'s sync does the same, and the close-out and the rebase and resolve job get it through `flai stream sync`. T-3882 records it as an ADR first, as the goal asks.

Tasks and layers:

1. T-3882, the ADR.
2. T-3884, which moves `runInstalls` from `flai/cmd/accept_install.go` to `flai/internal/verify/install.go`, since `storygit` cannot import `cmd` and `verify` already gives a sync its lint fix. T-3889, the documents, runs beside it.
3. T-3886, the sync step, its wiring, and the test that reproduces I-0454.
4. T-3893, which closes I-0454.

Touches, by source:

- Layout, read from the code: `flai/cmd/accept_install.go` and its test hold ADR-0185's runner. `flai/internal/storygit/sync.go` holds `Sync`, `Rebase`, and `afterClean`, where the old merge base and the commit rebased onto are known. `flai/cmd/stream.go` and `flai/internal/taskdone/taskdone.go` are the two callers of `storygit.Sync`, and `flai/cmd/stream_sync.go` prints a sync's result. `scripts/close-out.sh` and the rebase and resolve job run `flai stream sync`, so they are not touched.
- New files, named by the tasks: `flai/internal/verify/install.go`, `flai/internal/verify/install_test.go`, `flai/internal/storygit/install.go`, and `flai/internal/storygit/install_test.go`.
- Design and docs: `design/system/project-manifest.md` holds the `projects[].install` bullet, `docs/users/flai.md` the Story branches bullets and the install paragraph, and `docs/operators/settings.md` the two `install` rows. `docs/users/flai-reference.md` is regenerated from `flai stream sync`'s help.
- ADR: `design/adrs/README.md`. T-3882 adds the ADR's own file once it has a number.
- Issue: I-0454's file and `design/issues/summary.md`, for the close.
- Co-change: `flai touches suggest` ranks `design/system/flai-cli.md` first, at 21%. It is left out, since it says nothing of installs or sync's steps after a rebase. Nothing else it lists bears on the change.

No folder touch, and no `after`: the story reads nothing another open story writes.

Figures:

- Forecast: flai gave 38m, 112 s per unit of size times 20. It is raised to 1h because the five tasks run over the sync path that every story uses, with real-git tests, and recent close-outs alone took 14 to 31 minutes. The delivery moves by the same 22 minutes.
- Cost of delay: 12.50 USD a week, as `flai cod` works it out from the operator's input of 5m lost per 168h cycle at 150 USD an hour. It stands. The issue has one instance. In this repository the flaiover tiers already install `--if-needed`, so the loss falls on projects whose tiers do not.

### Accepted by the orchestrator

- Verified: d2c9fee8975380012e85af02f9c0a5a15c98d974
- At: 2026-12-09T17:27:48Z

Verdict: pass — verifier checked d2c9fee; flai verify S-0914 --last passed every step (check, gofmt, vet, golangci-lint, markdown, integration, smoke).
- 1: flai/internal/storygit/sync.go, flai/internal/storygit/install.go, flai/internal/storygit/install_test.go, flai/internal/verify/install.go, flai/internal/verify/install_test.go, flai/cmd/stream.go, flai/cmd/stream_sync.go, flai/cmd/stream_sync_test.go, flai/internal/taskdone/taskdone.go, flai/cmd/accept_install.go, flai/cmd/accept.go, design/adrs/0354-flai-stream-sync-and-flai-task-done-s-sync-run-a-sub-project-s-install-command.md, design/system/project-manifest.md, docs/users/flai.md, docs/operators/settings.md, docs/users/flai-reference.md
- 2: design/issues/I-0454-flai-stream-sync-and-the-close-out-do-not-reinstall-a-worktree-s-dependencies.md, design/issues/summary.md
