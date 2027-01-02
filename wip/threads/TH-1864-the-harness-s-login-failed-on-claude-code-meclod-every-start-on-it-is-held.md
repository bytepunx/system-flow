---
id: TH-1864
title: "The harness's login failed on claude-code meclod: every start on it is held until the login is renewed"
anchor:
  path: system-flow.yaml
status: resolved
participants: [flai serve]
created: 2027-01-02T09:36:01Z
updated: 2027-01-02T09:38:30Z
---

# TH-1864 The harness's login failed on claude-code meclod: every start on it is held until the login is renewed

On system-flow.yaml.

## Entries

### 2027-01-02T09:36:01Z flai serve
flai serve holds every start on `claude-code meclod`, in every project this host serves: a run on it ended on the harness's failed login (authentication_failed), and the hold was set at 2027-01-02T09:35:56Z by orchestrator's run started at 2027-01-02T09:34:22Z in this project.

Renew the harness's login on the host, such as with `claude /login` for Claude Code. flai serve lets one start through as a probe each time the hold's backoff passes, from 5 minutes doubling up to 60; the next probe after the login is renewed ends clean, clears the hold, and resolves this thread.

To lift the hold now, **Clear the hold**.

```flai-actions
[
  {
    "method": "budget.clear",
    "params": {
      "provider": "claude-code meclod"
    },
    "label": "Clear the hold",
    "follow": {
      "kind": "answer"
    }
  }
]
```

### 2027-01-02T09:38:30Z flai serve
Resolved: The login hold on `claude-code meclod` cleared outside this flai serve: by hand, from the dashboard's **Clear the hold** or on the host, or by a change of the harness's program, arguments, or login. Starts on it go again.
