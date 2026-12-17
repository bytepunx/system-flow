---
id: D-0768
title: "flai host autostart enable on Linux does not restart a flai-host unit already running, so the dashboard's host.autostart request is not cut by its own host's restart; launchd's enable reloads the agent"
kind: decision
sources: [S-0986, T-4200]
topics: [host, dashboard, flai, operations]
paths: [flai/internal/autostart/systemd.go, flai/internal/autostart/launchd.go, flai/internal/hostapi/writes_host.go]
date: 2026-12-17
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0768 flai host autostart enable on Linux does not restart a flai-host unit already running, so the dashboard's host.autostart request is not cut by its own host's restart; launchd's enable reloads the agent

S-0986 built `flai host autostart` ([ADR-0390](../adrs/0390-flai-host-autostart-installs-a-per-user-service-that-starts-flai-host-when-the.md)), which the Host page switches through the host API method `host.autostart`. That request reaches flai through the host the service may itself run. Its narrative, `wip/archive/agents/S-0986.md`, records under Decisions:

> T-4200's systemd enable does not restart a unit already running, so the dashboard's host.autostart request is not cut by its own host's restart; launchd's enable reloads the agent. Both read back the unit's command for status.

So `enable` in `flai/internal/autostart/systemd.go` runs `systemctl --user daemon-reload` and `enable --now`, never `restart`. A unit already running keeps the command and `PATH` it started with until it next starts, even though the unit file now holds the new ones; `status` reads the command back from the unit file. On macOS, `flai/internal/autostart/launchd.go` runs `launchctl bootout` and then `bootstrap`, which does stop and start a loaded agent. A change that makes Linux restart on enable would cut the dashboard's own request; turning the service off is already sent with `retry: false` for that reason (`design/system/flaiover-dashboard.md`).
