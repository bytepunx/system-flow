---
id: TH-1651
title: The host's flai 1.136.1 is older than flai 1.136.2 in this project's history
anchor:
  path: system-flow.yaml
status: resolved
participants: [flai serve]
created: 2026-12-28T18:33:00Z
updated: 2026-12-29T07:31:18Z
---

# TH-1651 The host's flai 1.136.1 is older than flai 1.136.2 in this project's history

On system-flow.yaml.

## Entries

### 2026-12-28T18:33:00Z flai serve
flai serve, and the MCP server it has flai host keep for this project, run flai 1.136.1, older than flai 1.136.2, the newest release tagged in this project's history. They may lack rules and fields the project already uses, and flai task done refuses while the minor version differs (ADR-0142).

auto-upgrade is on for this project, and flai serve first asked flai host for flai 1.136.2 at 2026-12-25T12:30:31Z, but it is still not installed; the host's last answer: flai self-upgrade: resolve flai 1.136.2: bytepunx/system-flow has no published release tagged flai/v1.136.2 (drafts and prereleases are not published); published are 1.136.1, 1.136.0, 1.135.5, 1.135.4, 1.135.3, 1.135.2, 1.135.1, 1.135.0, 1.134.0, 1.133.0 and 407 older: choose one of them, or give no version for the newest.

**Upgrade flai** installs flai 1.136.2 on the host and restarts flai there; the dashboard asks first, and follows the upgrade on the Host page until flai is back.

flai serve asks once for each release: a newer one asks again.

```flai-actions
[
  {
    "method": "host.upgrade",
    "params": {
      "version": "1.136.2"
    },
    "label": "Upgrade flai",
    "follow": {
      "kind": "upgrade"
    },
    "confirm": "Upgrade flai on the host to 1.136.2? flai restarts, and the dashboard reconnects once it is back."
  }
]
```

### 2026-12-29T07:31:18Z flai serve
Resolved: flai 1.136.9 is installed, at or above flai 1.136.2, so flai serve resolves this thread (ADR-0392).
