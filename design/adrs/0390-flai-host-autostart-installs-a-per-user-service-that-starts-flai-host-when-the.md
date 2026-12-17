---
id: ADR-0390
title: "flai host autostart installs a per-user service that starts flai host when the machine starts, a systemd user unit on Linux and a LaunchAgent on macOS, and the dashboard's Host page switches it through host.autostart behind the host host action"
status: accepted
date: 2026-12-17
supersedes: []
superseded_by: []
refines: [ADR-0040]
topics: [host, dashboard]
---

# ADR-0390 flai host autostart installs a per-user service that starts flai host when the machine starts, a systemd user unit on Linux and a LaunchAgent on macOS, and the dashboard's Host page switches it through host.autostart behind the host host action

## Context

[ADR-0040](0040-one-flai-host-per-machine-runs-flai-serve-and-each-project-s-mcp-server-as-its.md) made `flai host` the one process per machine that keeps `flai serve` and the MCP servers running, and [ADR-0062](0062-flai-host-restarts-the-dashboard-container-flai-dashboard-recorded-when-it-is.md) made it start the recorded dashboard container again when it is gone. Nothing starts `flai host` itself. After the machine restarts, the board, the agents, and the MCP servers stay down until the operator opens a shell and runs `flai dashboard` in a project ([I-0492](../issues/I-0492-nothing-starts-flai-host-and-the-dashboard-again-after-the-machine-restarts-so.md)). [ADR-0385](0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md) makes that trip to the shell friction to remove.

## Decision

**`flai host autostart` installs a per-user service that starts `flai host` when the machine starts, a systemd user unit on Linux and a LaunchAgent on macOS, and the dashboard's Host page switches it through `host.autostart` behind the `host` host action.**

1. **The command.** `flai host autostart enable` writes the service and starts it, `disable` stops it and removes it, and `status` says whether it is installed, enabled, and running, the command it runs, and why it is refused where it is. Each takes `--json`. `flai host status` reports the same under `autostart`. `disable` leaves a host that runs alone: it stops only the service's own.
2. **What it runs.** The service runs `<flai> host --config <config>` in the foreground: the absolute path of the flai that ran `enable`, and the config file it ran with, as `flai dashboard` starts the host. It sets `PATH` to the `PATH` of the process that ran `enable`, since a user service's own `PATH` lacks the folders git, docker, and an agent's harness live in. Enabling again writes the service again, so a moved flai or a new `PATH` is taken up by running `enable` once more.
3. **Linux.** The unit is `~/.config/systemd/user/flai-host.service` (`$XDG_CONFIG_HOME` honoured), with `Restart=on-failure`, `RestartSec=5`, and `WantedBy=default.target`. `enable` runs `systemctl --user daemon-reload` and `systemctl --user enable --now flai-host.service`, then `loginctl enable-linger <user>` so the user manager, and the unit, start at boot without a login. A refused linger is reported, not a failure: the unit then starts at the user's first login. With no systemd user manager answering, `enable` is refused, naming the step that remains; on WSL that is `systemd=true` under `[boot]` in `/etc/wsl.conf` and `wsl --shutdown`. On WSL the unit starts when the WSL machine starts, which Windows does when something first runs in WSL, not at Windows' own start; starting WSL at logon is a step on the Windows side, which the operators guide names.
4. **macOS.** The agent is `~/Library/LaunchAgents/dev.system-flow.flai-host.plist`, with `RunAtLoad` and `KeepAlive` set to `SuccessfulExit: false`, loaded with `launchctl bootstrap gui/<uid>` and removed with `launchctl bootout`. It starts at the user's login.
5. **Elsewhere.** Windows and every other platform are refused with the reason and what remains: starting `flai dashboard` from the platform's own scheduler.
6. **No loop.** A host the service starts while another host holds the address, such as one `flai dashboard` started first, exits 0, which neither manager restarts. A host that `flai host stop` ends also exits 0. A crash exits non-zero and is restarted.
7. **Upgrades.** `flai host upgrade` replaces the host with `exec` in place, so the service keeps its process and its PID, and the upgraded host stays the service's. A flai installed at another path needs `enable` again, as item 2 says.
8. **The dashboard.** Nothing more is needed to bring it back: the started host finds the recorded container gone and starts it again (ADR-0062), retrying with its back-off while Docker comes up.
9. **The Host page.** The host API method `host.autostart`, behind the `host` host action as `host.process` is, takes `{"enabled": true|false}` and runs `flai host autostart enable` or `disable`. The Host page shows the state `host.status` reports, with the refusal's reason where there is one, and offers the switch while the `host` action is on.

## Consequences

- After a restart the host, the MCP servers, `flai serve`, and the dashboard come back with no shell, once the operator has turned the start at boot on, in the install runbook's step or on the Host page.
- Turning it on is a step of its own: `flai dashboard` installs no service unasked, so a machine whose operator wants nothing running at boot keeps that.
- The service runs with the `PATH` captured at `enable`; a tool installed later in a new folder is not found until `enable` runs again.
- A `systemctl --user stop flai-host` stops the host and its children, as `flai host stop` does.

## Alternatives considered

- **Docker's restart policy for the dashboard.** Docker refuses `--restart` beside `--rm` (ADR-0062), and it would bring back the dashboard alone, with no flai on the host to answer it.
- **cron `@reboot`.** No restart on a crash, no status to report, absent on macOS by default, and a crontab edit is harder to undo exactly.
- **A system-wide unit.** Needs root and would run as root unless told otherwise; flai's state is the user's.
- **Installing the service from `flai dashboard` unasked.** It would change what the machine runs at boot without the operator saying so.
