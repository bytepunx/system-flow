---
id: TH-1442
title: The host's flai 1.115.56 is older than flai 1.115.57 in this project's history
anchor:
  path: system-flow.yaml
status: resolved
participants: [flai serve]
created: 2026-12-11T00:05:47Z
updated: 2026-12-17T14:16:34Z
---

# TH-1442 The host's flai 1.115.56 is older than flai 1.115.57 in this project's history

On system-flow.yaml.

## Entries

### 2026-12-11T00:05:47Z flai serve
flai serve, and the MCP server it has flai host keep for this project, run flai 1.115.56, older than flai 1.115.57, the newest release tagged in this project's history. They may lack rules and fields the project already uses, and flai task done refuses while the minor version differs (ADR-0142).

auto-upgrade is on for this project, and flai serve first asked flai host for flai 1.115.57 at 2026-12-10T23:04:50Z, but it is still not installed; the host's last answer: flai self-upgrade: resolve flai 1.115.57: bytepunx/system-flow has no published release tagged flai/v1.115.57 (drafts and prereleases are not published); published are 1.115.56, 1.115.55, 1.115.54, 1.115.53, 1.115.52, 1.115.51, 1.115.50, 1.115.49, 1.115.48, 1.115.47 and 337 older: choose one of them, or give no version for the newest.

Upgrade it in a shell on the host with: flai host upgrade --version 1.115.57.

flai serve asks once for each release: a newer one asks again.

### 2026-12-17T14:16:34Z flai serve
Resolved: flai 1.127.10 is installed, at or above flai 1.115.57, so flai serve resolves this thread (ADR-0392).
