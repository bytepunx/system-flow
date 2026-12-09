---
id: T-3884
type: task
nature: improvement
title: Move the sub-project install runner from cmd into the verify package so a sync can call it
status: done
parent: S-0914
owner: alex
created: 2026-12-09T05:07:51Z
updated: 2026-12-09T16:25:59Z
transitions:
  - to: ready
    at: 2026-12-09T16:06:00Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T16:07:29Z
    by: agent-S-0914
  - to: done
    at: 2026-12-09T16:25:59Z
    by: agent-S-0914
stream: S-0914
tags: [flai]
touches: [flai/internal/verify/install.go, flai/internal/verify/install_test.go, flai/cmd/accept_install.go, flai/cmd/accept_install_test.go, flai/cmd/accept.go]
after: [T-3882]
usage:
  source: log
  seconds: 1110
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 38
      output: 247
      cache_read: 2084418
      cache_write: 66041
      cost: 0.8467
---
# T-3884 Move the sub-project install runner from cmd into the verify package so a sync can call it

## Work

`runInstalls`, `installRun`, and `outputTail` in `flai/cmd/accept_install.go` run ADR-0185's installs, but package `cmd` cannot be called from `storygit` or `taskdone`. Move them to `flai/internal/verify/install.go` and export what callers need: the run, its JSON shape (`project`, `command`, `ok`, `error`), and the failed line that names the command to run by hand. `verify` already gives a sync its lint fix through `verify.CheckoutFix`, so the install belongs beside it. `storygit` cannot import `verify`, since `verify` imports `storygit`.

Keep `flai accept`'s behaviour and output unchanged: `installAccepted` stays in `cmd` and calls the moved runner. Move the runner's tests (`TestRunInstallsRunsEachMatchingProjectOnceInOrder`, `TestRunInstallsRecordsAFailureAndGoesOn`) to `flai/internal/verify/install_test.go`. Leave the accept tests in `flai/cmd/accept_install_test.go`.

Waits for T-3882, whose ADR fixes the shape the sync will call.

## Done when

- The runner lives in `flai/internal/verify/install.go` with its tests, and `flai accept` uses it.
- `flai accept`'s text and `--json` output are as before, and its install tests pass.
- `flai test` passes on the changed paths.

## Notes

A move with no change of behaviour, kept apart so that the sync task's diff shows only the new step.
