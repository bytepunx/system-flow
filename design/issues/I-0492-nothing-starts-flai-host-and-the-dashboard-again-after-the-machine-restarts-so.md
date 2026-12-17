---
id: I-0492
title: Nothing starts flai host and the dashboard again after the machine restarts, so the operator opens a shell
class: efficiency
status: closed
count: 1
first_reported: 2026-12-16T16:26:28Z
last_reported: 2026-12-16T16:26:28Z
updated: 2026-12-17T12:58:23Z
---

# I-0492 Nothing starts flai host and the dashboard again after the machine restarts, so the operator opens a shell

## Description
Nothing starts flai host and the dashboard again after the machine restarts, so the operator opens a shell

## Instances

### 2026-12-16T16:26:28Z
Story: S-0977.
flai host keeps its processes and the dashboard's container running while it runs, and nothing starts flai host itself at boot. After a restart of the machine the operator runs flai dashboard in a shell in one project. No guide says how to have the machine start it, and flai installs no unit for it. Found while listing what the operator still does in a shell (ADR-0385); the cost of one occurrence was not measured.

## Remediation

Story S-0986 remediates this issue, created from it at 2026-12-17T08:26:28Z.
Closed 2026-12-17T12:58:23Z: S-0986: ADR-0390. `flai host autostart enable` installs a per-user service, a systemd user unit or a LaunchAgent, that starts `flai host` when the machine starts, and the host then starts the recorded dashboard again (ADR-0062). The Host page's Start at boot switch turns it on and off through host.autostart behind the host host action, and the install runbook turns it on. What stays in a shell, Windows, WSL without systemd, and the Windows task that starts WSL at logon, is listed with its reason in the operators guide.
