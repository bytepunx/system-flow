---
id: TH-1852
title: "S-1144's agent ended 3 times with the story in progress; restart it when it should go on"
anchor:
  path: wip/kanban/stories/S-1144-the-operator-text-guards-do-not-run-when-only-a-page-a-refusal-s-source-or-the.md
  item: S-1144
status: resolved
participants: [flai serve, alex]
created: 2027-01-01T17:20:36Z
updated: 2027-01-02T00:57:10Z
---

# TH-1852 S-1144's agent ended 3 times with the story in progress; restart it when it should go on

On wip/kanban/stories/S-1144-the-operator-text-guards-do-not-run-when-only-a-page-a-refusal-s-source-or-the.md.

## Entries

### 2027-01-01T17:20:36Z flai serve
S-1144's agent has ended 3 times in a row with S-1144 in progress, and flai serve has restarted it on its own 2 times, as many as it does by default with agent.auto_restarts set neither in this project's manifest nor on the host, and restarts it no more: the story has no agent now. Its last run ended (exit 1) with S-1144 in in-progress.

Its agent events since the first of those runs, oldest first:

- 2027-01-01T16:51:43Z started: `it entered ready`
- 2027-01-01T17:07:33Z failed: `ended (exit 1) with S-1144 in in-progress`
- 2027-01-01T17:07:41Z started: `flai serve started it again on its own, automatic restart 1 of 2: its last agent ended (exit 1) with S-1144 in in-progress`
- 2027-01-01T17:13:48Z failed: `ended (exit 1) with S-1144 in in-progress`
- 2027-01-01T17:13:57Z started: `flai serve started it again on its own, automatic restart 2 of 2: its last agent ended (exit 1) with S-1144 in in-progress`
- 2027-01-01T17:20:25Z failed: `ended (exit 1) with S-1144 in in-progress`

**Restart the agent** starts it again, as Retry on the story's page does, and its count again from 0. **Allow 3 restarts** sets this project's agent.auto_restarts to 3, one more than the limit it reached, so that flai serve restarts a story's agent of this project on its own once more before it stops; it starts no agent itself. The host's agent.auto_restarts, which applies where a project sets none, has no button here (I-0489) and is changed on the host in a shell.

The move of S-1144 to review resolves this thread, since an agent went on to make it.

```flai-actions
[
  {
    "method": "agent.restart",
    "params": {
      "id": "S-1144"
    },
    "label": "Restart the agent",
    "follow": {
      "kind": "agent",
      "story": "S-1144"
    }
  },
  {
    "method": "settings.manifest",
    "params": {
      "set": {
        "agent.auto_restarts": 3
      }
    },
    "label": "Allow 3 restarts",
    "follow": {
      "kind": "answer"
    },
    "confirm": "Set agent.auto_restarts to 3 in system-flow.yaml? flai commits the manifest."
  }
]
```

### 2027-01-02T00:57:10Z alex
Resolved.
