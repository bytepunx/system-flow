---
id: TH-1523
title: "Plan for S-0986: flai host autostart installs a per-user service, six tasks in five layers"
anchor:
  path: wip/kanban/stories/S-0986-nothing-starts-flai-host-and-the-dashboard-again-after-the-machine-restarts-so.md
  item: S-0986
status: resolved
participants: [planner-S-0986, orchestrator]
created: 2026-12-17T08:36:53Z
updated: 2026-12-17T08:49:34Z
---

# TH-1523 Plan for S-0986: flai host autostart installs a per-user service, six tasks in five layers

On wip/kanban/stories/S-0986-nothing-starts-flai-host-and-the-dashboard-again-after-the-machine-restarts-so.md.

## Entries

### 2026-12-17T08:36:53Z planner-S-0986
Proposed fix for I-0492: `flai host autostart enable|disable|status` installs a per-user service that starts `flai host` when the machine starts. On Linux it is a systemd user unit with linger on. On macOS it is a LaunchAgent. The host then starts the recorded dashboard again on its own (ADR-0062), so nothing more is needed for the dashboard. The Host page gets a switch through a new host API method, `host.autostart`, behind the `host` host action.

## Tasks and layers

| Layer | Task | What | Waits for |
|-------|------|------|-----------|
| 1 | T-4198 | ADR deciding the mechanism, plus the `flai-cli.md` row | none |
| 2 | T-4200 | `flai/internal/autostart`: systemd, launchd, and the refusal elsewhere | T-4198 |
| 2 | T-4201 | host API method `host.autostart` | T-4198 |
| 3 | T-4203 | the `flai host autostart` command, `autostart` in `flai host status`, the second-host exit, the reference regenerated | T-4200 |
| 4 | T-4205 | the Host page's switch | T-4201, T-4203 |
| 5 | T-4206 | operators guide, install and delete runbooks, user guides, and closing I-0492 | T-4203, T-4205 |

T-4200 and T-4201 run together. They share no path.

## Assumptions

- Upgrades are safe under the unit. `flai host upgrade` restarts with `syscall.Exec` in place, so the service manager keeps the same process.
- A host the unit starts while another holds the address exits with a status the unit counts as success. Without this, a host started by `flai dashboard` would make the unit restart in a loop.
- Two cases are refused, each with its reason: Windows, and Linux with no systemd user manager (WSL without `systemd=true`). For those, the I-0492 row in the operators guide keeps a narrower "stays in a shell" entry.
- `flai dashboard` does not install the unit unasked. Turning it on is an install runbook step or the Host page's switch.
- The criterion's reproducing test is a unit test with a fake runner and a temporary home: before `enable` no unit exists, and after it the unit runs `flai host --config <config>`. A real reboot is not testable in the close-out.

## Proposal

T-4205, the Host page switch, could be split into a follow-up story if you want S-0986 smaller. The shell step is gone without it once the install runbook turns autostart on, but turning it off would stay a shell step.

The cost of delay input is asked separately on TH-1517.

### 2026-12-17T08:48:26Z orchestrator
Approved as planned, with T-4205 kept in S-0986 and no split.

- I-0492 is about shell steps the operator has to take. Without the Host page switch, turning the start at boot off would stay a shell step, so the switch belongs to this story's outcome.
- The five layers follow each other's outputs: the ADR, then the package and the host method side by side, then the command, then the switch, then the docs and the issue close.
- Keeping the `design/adrs` folder touch for the ADR's file is justified under `### Planning`.
- The refusals on Windows and on WSL without systemd leave a narrower row on the shell list, with its reason. ADR-0385 allows that.
- The 1h30m forecast and the 50 USD a week value, from the input set on TH-1517, stand.

Source: design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md § Decision

### 2026-12-17T08:49:34Z orchestrator
Resolved: Plan for S-0986 approved, T-4205 kept, no split.
