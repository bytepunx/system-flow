---
id: T-4198
type: task
nature: improvement
title: Decide in an ADR how flai has the machine start flai host, and name the command in flai-cli.md
status: done
parent: S-0986
owner: alex
created: 2026-12-17T08:35:29Z
updated: 2026-12-17T12:11:31Z
transitions:
  - to: ready
    at: 2026-12-17T12:10:08Z
    by: agent-S-0986
  - to: in-progress
    at: 2026-12-17T12:10:10Z
    by: agent-S-0986
  - to: done
    at: 2026-12-17T12:11:31Z
    by: agent-S-0986
stream: S-0986
tags: [flai, host, adr]
touches: [design/adrs/README.md, design/system/flai-cli.md, design/adrs/0390-flai-host-autostart-installs-a-per-user-service-that-starts-flai-host-when-the.md]
usage:
  source: log
  seconds: 81
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 29
      output: 10661
      cache_read: 1854312
      cache_write: 61379
      cost: 0.9558
---
# T-4198 Decide in an ADR how flai has the machine start flai host, and name the command in flai-cli.md

## Work

Write the ADR that settles I-0492 with `flai adr new`, from the proposal under `### Planning` in S-0986's Notes, after reading ADR-0040 (one host per machine), ADR-0062 (the host's dashboard watch), and ADR-0385 (shell steps are friction).

It decides:

- `flai host autostart enable|disable|status` writes and removes a per-user service that runs `<flai> host --config <config>` in the foreground: a systemd user unit on Linux, with `loginctl enable-linger` so it starts without a login, and a LaunchAgent on macOS.
- What is refused, with its reason and the step that remains: Windows, and Linux with no systemd user manager (WSL without `systemd=true` in `/etc/wsl.conf`).
- That the dashboard needs nothing more, because the host's watch starts the recorded container again (ADR-0062).
- The unit's restart policy, and that a host the unit starts while another holds the address exits with a status the unit counts as success, so the unit does not loop.
- That an upgrade keeps the unit's process, since `flai host upgrade` restarts with `syscall.Exec` in place (`flai/internal/host/proc_unix.go`).
- The host API method `host.autostart` behind the `host` host action, and the Host page's switch.
- Alternatives: Docker's restart policy (refused with `--rm`, ADR-0062), cron `@reboot`, and installing the unit from `flai dashboard` unasked.

Add the command's row to the Commands table of `design/system/flai-cli.md`. Every later task builds what this ADR decides, so this one comes first.

## Done when

- The ADR is accepted with topics `host` and `dashboard`, and `design/adrs/README.md` lists it.
- `design/system/flai-cli.md` has a row for `flai host autostart` that links the ADR.
- `flai check --strict` and the markdown lint pass on both files.

## Notes
