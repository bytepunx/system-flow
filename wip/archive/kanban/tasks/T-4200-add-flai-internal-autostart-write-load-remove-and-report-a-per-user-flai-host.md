---
id: T-4200
type: task
nature: feature
title: "Add flai/internal/autostart: write, load, remove, and report a per-user flai host service on systemd and launchd"
status: done
parent: S-0986
owner: alex
created: 2026-12-17T08:35:40Z
updated: 2026-12-17T12:32:52Z
transitions:
  - to: ready
    at: 2026-12-17T12:11:50Z
    by: agent-S-0986
  - to: in-progress
    at: 2026-12-17T12:11:50Z
    by: agent-S-0986
  - to: done
    at: 2026-12-17T12:32:52Z
    by: agent-S-0986
stream: S-0986
tags: [flai, host]
touches: [flai/internal/autostart/autostart.go, flai/internal/autostart/systemd.go, flai/internal/autostart/launchd.go, flai/internal/autostart/unsupported.go, flai/internal/autostart/autostart_test.go, docs/operators/settings.md]
after: [T-4198]
usage:
  source: log
  seconds: 1262
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 38
      output: 13664
      cache_read: 2376667
      cache_write: 78670
      cost: 1.2251
---
# T-4200 Add flai/internal/autostart: write, load, remove, and report a per-user flai host service on systemd and launchd

## Work

Add the package `flai/internal/autostart`, as T-4198's ADR decides. It waits for T-4198 because the ADR fixes the unit's contents, its restart policy, and what is refused.

- `autostart.go`: the platform-neutral API: `Enable(exe, config)`, `Disable()`, and `Status()`, the last answering whether a unit is installed, whether it is enabled and running, the command it runs, and, when refused, why. Commands run through `execx.Runner`, and the home folder is a field, so tests run no real service manager.
- `systemd.go` (Linux): writes `~/.config/systemd/user/flai-host.service`, runs `systemctl --user daemon-reload` and `enable --now`, and `loginctl enable-linger` for the user, reporting a refused linger without failing. It refuses when no systemd user manager answers, naming `/etc/wsl.conf`'s `systemd=true` on WSL.
- `launchd.go` (macOS): writes a LaunchAgent plist under `~/Library/LaunchAgents/` with `RunAtLoad`, and loads it with `launchctl bootstrap gui/<uid>`; `Disable` runs `bootout` and removes it.
- `unsupported.go` (every other platform, Windows included): refuses with the reason and the step that remains.
- `autostart_test.go`: the unit and plist name the flai binary and `host --config <config>`; enable and disable run the expected commands in order and are idempotent; a missing systemd user manager is refused with its reason.

## Done when

- `go test ./internal/autostart/...` passes on Linux, and `GOOS=darwin` and `GOOS=windows` builds of the package compile.
- The test that enables a unit with a fake runner and a temporary home finds the unit file, and the `systemctl --user enable --now` call, that would start `flai host` when the machine starts.
- `flai test` on the package's files passes.

## Notes
