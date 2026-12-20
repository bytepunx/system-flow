---
id: TH-1554
title: "The board is starved: nothing in ready can start and no backlog story can be promoted"
anchor:
  path: wip/kanban/board.md
status: resolved
participants: [flai serve]
created: 2026-12-20T08:26:21Z
updated: 2026-12-20T12:32:23Z
---

# TH-1554 The board is starved: nothing in ready can start and no backlog story can be promoted

On wip/kanban/board.md.

## Entries

### 2026-12-20T08:26:21Z flai serve
No story in ready can start, no backlog story can be promoted, and 1 in-progress lane stands idle. flai serve adds an entry here when the list below changes, at most once every 15 minutes, and resolves this thread once a story has been able to start, or be promoted, for 15 minutes.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator: a draft; finalize it.
- S-0998 Every prompt the story's agent gets is rendered from a baseline story role file, byte for byte as today: a draft; finalize it. It waits on TH-1530 Plan for S-0998: five tasks in four layers, the story role kept out of the strategic roles, cost of delay waiting on TH-1527.
- S-0999 A project adds to what its story's agent is told, per situation, below the marker, and flai role list, show, and definition cover the story role: a draft; finalize it. It waits on TH-1531 Plan for S-0999: four tasks in three layers, forecast 50m, cost of delay waiting on TH-1527.
- S-1000 The story role and sub-agent role files are changed like the board: flai upgrade treats them as the ADR decides, and a story that changes them is accepted by the operator alone: a draft; finalize it. It waits on TH-1532 Plan for S-1000: five tasks in three layers, forecast 45m, cost of delay waiting on TH-1527.
- S-1001 The explorer and the verifier are role files whose definitions flai generates, and the story role names the sub-agents it may hand work to: a draft; finalize it. It waits on TH-1533 Plan for S-1001: six tasks in five layers, forecast 1h34m, cost of delay waiting on TH-1527.
- S-1002 flai guard reads what the story's agent and its sub-agents may do from their role files, above a floor no file loosens: a draft; finalize it. It waits on TH-1534 Plan for S-1002: four tasks in four layers, forecast 1h45m, cost of delay waiting on TH-1527.
- S-1003 flai serve starts and resumes a story's agent on the events its story role's trigger names, with the role's auto_restarts under the manifest's: a draft; finalize it. It waits on TH-1535 Plan for S-1003: five tasks in four layers, forecast 1h13m, cost of delay waiting on TH-1527.
- S-1004 task_done runs the steps its story role's loop names, in an order flai check validates, with today's as the baseline: a draft; finalize it. It waits on TH-1536 Plan for S-1004: five tasks in four layers, forecast 1h, cost of delay waiting on TH-1527.
- S-1005 A project defines more than one story role and chooses which works a story, shown in flai role list, item_get, and the dashboard: a draft; finalize it.
- S-1006 Text that both a convention and the story role's prompts carry is kept once, in the convention or in the role's body: a draft; finalize it. It waits on TH-1538 Plan for S-1006: two tasks in two layers, forecast 54m, cost of delay waiting on TH-1527.
- S-1007 A project's own story role changes its story agent end to end with no flai release, and a runbook says how to change each part: a draft; finalize it.

### 2026-12-20T12:13:26Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 1 in-progress lane stands idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

Each backlog story, in the pull order, and the decision it waits on:

- S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator: a draft; finalize it.
- S-0998 Every prompt the story's agent gets is rendered from a baseline story role file, byte for byte as today: a draft; finalize it. It waits on TH-1530 Plan for S-0998: five tasks in four layers, the story role kept out of the strategic roles, cost of delay waiting on TH-1527.
- S-0999 A project adds to what its story's agent is told, per situation, below the marker, and flai role list, show, and definition cover the story role: a draft; finalize it. It waits on TH-1531 Plan for S-0999: four tasks in three layers, forecast 50m, cost of delay waiting on TH-1527.
- S-1000 The story role and sub-agent role files are changed like the board: flai upgrade treats them as the ADR decides, and a story that changes them is accepted by the operator alone: a draft; finalize it. It waits on TH-1532 Plan for S-1000: five tasks in three layers, forecast 45m, cost of delay waiting on TH-1527.
- S-1001 The explorer and the verifier are role files whose definitions flai generates, and the story role names the sub-agents it may hand work to: a draft; finalize it. It waits on TH-1533 Plan for S-1001: six tasks in five layers, forecast 1h34m, cost of delay waiting on TH-1527.
- S-1002 flai guard reads what the story's agent and its sub-agents may do from their role files, above a floor no file loosens: a draft; finalize it. It waits on TH-1534 Plan for S-1002: four tasks in four layers, forecast 1h45m, cost of delay waiting on TH-1527.
- S-1003 flai serve starts and resumes a story's agent on the events its story role's trigger names, with the role's auto_restarts under the manifest's: a draft; finalize it. It waits on TH-1535 Plan for S-1003: five tasks in four layers, forecast 1h13m, cost of delay waiting on TH-1527.
- S-1004 task_done runs the steps its story role's loop names, in an order flai check validates, with today's as the baseline: a draft; finalize it. It waits on TH-1536 Plan for S-1004: five tasks in four layers, forecast 1h, cost of delay waiting on TH-1527.
- S-1005 A project defines more than one story role and chooses which works a story, shown in flai role list, item_get, and the dashboard: a draft; finalize it.
- S-1006 Text that both a convention and the story role's prompts carry is kept once, in the convention or in the role's body: a draft; finalize it. It waits on TH-1538 Plan for S-1006: two tasks in two layers, forecast 54m, cost of delay waiting on TH-1527.
- S-1007 A project's own story role changes its story agent end to end with no flai release, and a runbook says how to change each part: a draft; finalize it.
- S-1023 The dashboard's Template upgrade page fails on every project: flai's upgrade host methods refuse the project field the dashboard adds to every call: a draft; finalize it.

### 2026-12-20T12:32:23Z flai serve
Resolved: S-1023 The dashboard's Template upgrade page fails on every project: flai's upgrade host methods refuse the project field the dashboard adds to every call in ready can start, so the board is no longer starved.
