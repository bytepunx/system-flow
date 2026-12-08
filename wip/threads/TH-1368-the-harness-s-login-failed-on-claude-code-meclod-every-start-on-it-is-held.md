---
id: TH-1368
title: "The harness's login failed on claude-code meclod: every start on it is held until the login is renewed"
anchor:
  path: system-flow.yaml
status: resolved
participants: [flai serve]
created: 2026-12-08T03:08:14Z
updated: 2026-12-08T03:13:17Z
---

# TH-1368 The harness's login failed on claude-code meclod: every start on it is held until the login is renewed

On system-flow.yaml.

## Entries

### 2026-12-08T03:08:14Z flai serve
flai serve holds every start on `claude-code meclod`, in every project this host serves: a run on it ended on the harness's failed login (authentication_failed), and the hold was set at 2026-12-08T03:07:49Z by orchestrator's run started at 2026-12-08T03:07:48Z in this project.

Renew the harness's login on the host, such as with `claude /login` for Claude Code. flai serve lets one start through as a probe each time the hold's backoff passes, from 5 minutes doubling up to 60; the next probe after the login is renewed ends clean, clears the hold, and resolves this thread.

To lift the hold by hand, run `flai serve budget clear 'claude-code meclod'` in a shell on the host.

### 2026-12-08T03:13:17Z flai serve
Resolved: The login hold on `claude-code meclod` cleared outside this flai serve: by hand, with `flai serve budget clear`, or by a change of the harness's program, arguments, or login. Starts on it go again.
