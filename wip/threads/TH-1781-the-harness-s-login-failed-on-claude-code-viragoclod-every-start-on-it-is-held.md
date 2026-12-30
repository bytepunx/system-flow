---
id: TH-1781
title: "The harness's login failed on claude-code viragoclod: every start on it is held until the login is renewed"
anchor:
  path: system-flow.yaml
status: resolved
participants: [flai serve]
created: 2026-12-30T13:46:54Z
updated: 2026-12-30T13:48:00Z
---

# TH-1781 The harness's login failed on claude-code viragoclod: every start on it is held until the login is renewed

On system-flow.yaml.

## Entries

### 2026-12-30T13:46:54Z flai serve
flai serve holds every start on `claude-code viragoclod`, in every project this host serves: a run on it ended on the harness's failed login (authentication_failed), and the hold was set at 2026-12-30T13:46:36Z by S-0151's run started at 2026-12-30T13:46:34Z in /home/alex/git/bytepunx/authstar.

Renew the harness's login on the host, such as with `claude /login` for Claude Code. flai serve lets one start through as a probe each time the hold's backoff passes, from 5 minutes doubling up to 60; the next probe after the login is renewed ends clean, clears the hold, and resolves this thread.

To lift the hold now, **Clear the hold**.

```flai-actions
[
  {
    "method": "budget.clear",
    "params": {
      "provider": "claude-code viragoclod"
    },
    "label": "Clear the hold",
    "follow": {
      "kind": "answer"
    }
  }
]
```

### 2026-12-30T13:48:00Z flai serve
Resolved: The login hold on `claude-code viragoclod` cleared outside this flai serve: by hand, from the dashboard's **Clear the hold** or on the host, or by a change of the harness's program, arguments, or login. Starts on it go again.
