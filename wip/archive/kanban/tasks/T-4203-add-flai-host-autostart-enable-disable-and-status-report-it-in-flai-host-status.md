---
id: T-4203
type: task
nature: feature
title: Add flai host autostart enable, disable, and status, report it in flai host status, and keep a second host from looping the unit
status: done
parent: S-0986
owner: alex
created: 2026-12-17T08:35:54Z
updated: 2026-12-17T12:46:06Z
transitions:
  - to: ready
    at: 2026-12-17T12:33:26Z
    by: agent-S-0986
  - to: in-progress
    at: 2026-12-17T12:33:26Z
    by: agent-S-0986
  - to: done
    at: 2026-12-17T12:46:06Z
    by: agent-S-0986
stream: S-0986
tags: [flai, host]
touches: [flai/cmd/host.go, flai/cmd/host_autostart.go, flai/cmd/host_autostart_test.go, flai/cmd/host_test.go, docs/users/flai-reference.md, docs/operators/settings.md, flai/internal/autostart/launchd.go]
after: [T-4200]
usage:
  source: log
  seconds: 760
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 74
      output: 26814
      cache_read: 4663888
      cache_write: 154378
      cost: 2.4041
---
# T-4203 Add flai host autostart enable, disable, and status, report it in flai host status, and keep a second host from looping the unit

## Work

Add `flai host autostart enable|disable|status` in `flai/cmd/host_autostart.go`, registered in `newHostCmd` in `flai/cmd/host.go`. It calls T-4200's package with the running flai's path and the config file the host runs with, so it waits for T-4200.

- `enable` installs and starts the unit and prints what it wrote and whether linger is on; `disable` removes it, leaving a running host alone; `status` prints the unit's state. Each gives `--json`.
- `flai host status` reports `autostart` beside the host's processes, in its text and its JSON, which the dashboard reads in T-4205.
- `runHost` exits with the status the ADR names, which the unit counts as success, when `host.Run` answers `AlreadyRunningError`, so a unit started beside a host `flai dashboard` started does not restart in a loop.
- Tests in `flai/cmd/host_autostart_test.go` and `flai/cmd/host_test.go`: enable, disable, and status through a fake runner and a temporary home; the second-host exit; `host status` with and without a unit.
- Run `make flai-reference` to write the command's rows into `docs/users/flai-reference.md` and `docs/operators/settings.md`.

## Done when

- The test that reproduces I-0492 passes: before `flai host autostart enable` nothing would start `flai host` at boot, and after it the user unit that runs `flai host --config <config>` is written and enabled.
- `TestReferenceIsCurrent`, `TestFlagIndexIsCurrent`, and the `TestSettingsIndex` tests pass.
- `flai test` on the changed files passes.

## Notes
