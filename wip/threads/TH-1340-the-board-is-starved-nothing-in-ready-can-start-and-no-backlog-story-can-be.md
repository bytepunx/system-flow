---
id: TH-1340
title: "The board is starved: nothing in ready can start and no backlog story can be promoted"
anchor:
  path: wip/kanban/board.md
status: resolved
participants: [flai serve]
created: 2026-11-29T03:35:49Z
updated: 2026-11-29T08:15:18Z
---

# TH-1340 The board is starved: nothing in ready can start and no backlog story can be promoted

On wip/kanban/board.md.

## Entries

### 2026-11-29T03:35:49Z flai serve
No story in ready can start, no backlog story can be promoted, and 1 in-progress lane stands idle. flai serve adds an entry here when the list below changes, at most once every 15 minutes, and resolves this thread once a story has been able to start, or be promoted, for 15 minutes.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0241 Measure planned stories again with forked task sub-agents once a headless session offers forks: a draft; finalize it. It waits on TH-1165 S-0241 stays a draft: it is blocked until a headless session offers forks.

### 2026-11-29T07:35:34Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 2 in-progress lanes stand idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0241 Measure planned stories again with forked task sub-agents once a headless session offers forks: a draft; finalize it. It waits on TH-1165 S-0241 stays a draft: it is blocked until a headless session offers forks.
- S-0858 flai guard refuses a strategic agent's flai command when an argument is the word git and more words follow, so the curator cannot write a digest entry with --topic git unless it is the last flag: a draft; finalize it.

### 2026-11-29T07:50:54Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 1 in-progress lane stands idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0241 Measure planned stories again with forked task sub-agents once a headless session offers forks: a draft; finalize it. It waits on TH-1165 S-0241 stays a draft: it is blocked until a headless session offers forks.
- S-0859 The acceptance's rebase cannot settle the orchestrator's role file and the strategic-agents convention when two stories each add sentences to one of their one-line paragraphs, so the story is sent back: held (overlap): touches design/system/workflow.md, which S-0813 (in progress) touches too, and a trial merge of story/S-0813 at S-0859's base conflicts in design/system/flai-cli.md and design/system/workflow.md; starts when S-0813 moves to review, is cancelled, or is sent back.

### 2026-11-29T08:15:18Z flai serve
Resolved: Every in-progress lane is taken, so the board is no longer starved.
