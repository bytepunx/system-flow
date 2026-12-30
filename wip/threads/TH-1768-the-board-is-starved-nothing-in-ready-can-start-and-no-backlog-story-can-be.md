---
id: TH-1768
title: "The board is starved: nothing in ready can start and no backlog story can be promoted"
anchor:
  path: wip/kanban/board.md
status: resolved
participants: [flai serve]
created: 2026-12-30T11:55:50Z
updated: 2026-12-30T13:28:29Z
---

# TH-1768 The board is starved: nothing in ready can start and no backlog story can be promoted

On wip/kanban/board.md.

## Entries

### 2026-12-30T11:55:50Z flai serve
No story in ready can start, no backlog story can be promoted, and 1 in-progress lane stands idle. flai serve adds an entry here when the list below changes, at most once every 15 minutes, and resolves this thread once a story has been able to start, or be promoted, for 15 minutes.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set where reminders go, a webhook, a shell command, or both, in the Reminders section of the dashboard's [Configuration › Features](/settings/features) page.

Each backlog story, in the pull order, and the decision it waits on:

- S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator: no cost of delay value.
- S-0998 Every prompt the story's agent gets is rendered from a baseline story role file, byte for byte as today: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-0999 A project adds to what its story's agent is told, per situation, below the marker, and flai role list, show, and definition cover the story role: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1000 The story role and sub-agent role files are changed like the board: flai upgrade treats them as the ADR decides, and a story that changes them is accepted by the operator alone: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1001 The explorer and the verifier are role files whose definitions flai generates, and the story role names the sub-agents it may hand work to: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1002 flai guard reads what the story's agent and its sub-agents may do from their role files, above a floor no file loosens: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1003 flai serve starts and resumes a story's agent on the events its story role's trigger names, with the role's auto_restarts under the manifest's: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1004 task_done runs the steps its story role's loop names, in an order flai check validates, with today's as the baseline: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1005 A project defines more than one story role and chooses which works a story, shown in flai role list, item_get, and the dashboard: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1006 Text that both a convention and the story role's prompts carry is kept once, in the convention or in the role's body: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1007 A project's own story role changes its story agent end to end with no flai release, and a runbook says how to change each part: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).

### 2026-12-30T12:32:55Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 3 in-progress lanes stand idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set where reminders go, a webhook, a shell command, or both, in the Reminders section of the dashboard's [Configuration › Features](/settings/features) page.

Each backlog story, in the pull order, and the decision it waits on:

- S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator: no cost of delay value.
- S-0998 Every prompt the story's agent gets is rendered from a baseline story role file, byte for byte as today: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-0999 A project adds to what its story's agent is told, per situation, below the marker, and flai role list, show, and definition cover the story role: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1000 The story role and sub-agent role files are changed like the board: flai upgrade treats them as the ADR decides, and a story that changes them is accepted by the operator alone: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1001 The explorer and the verifier are role files whose definitions flai generates, and the story role names the sub-agents it may hand work to: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1002 flai guard reads what the story's agent and its sub-agents may do from their role files, above a floor no file loosens: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1003 flai serve starts and resumes a story's agent on the events its story role's trigger names, with the role's auto_restarts under the manifest's: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1004 task_done runs the steps its story role's loop names, in an order flai check validates, with today's as the baseline: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1005 A project defines more than one story role and chooses which works a story, shown in flai role list, item_get, and the dashboard: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1006 Text that both a convention and the story role's prompts carry is kept once, in the convention or in the role's body: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1007 A project's own story role changes its story agent end to end with no flai release, and a runbook says how to change each part: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1091 A sub-agent role config the claude-code harness refuses is accepted by flai agent set, every strategic start then fails with no thread to the operator, and a story made meanwhile keeps the refused block after the default is fixed: a draft; finalize it.

### 2026-12-30T12:48:08Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 3 in-progress lanes stand idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set where reminders go, a webhook, a shell command, or both, in the Reminders section of the dashboard's [Configuration › Features](/settings/features) page.

Each backlog story, in the pull order, and the decision it waits on:

- S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator: no cost of delay value.
- S-0998 Every prompt the story's agent gets is rendered from a baseline story role file, byte for byte as today: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-0999 A project adds to what its story's agent is told, per situation, below the marker, and flai role list, show, and definition cover the story role: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1000 The story role and sub-agent role files are changed like the board: flai upgrade treats them as the ADR decides, and a story that changes them is accepted by the operator alone: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1001 The explorer and the verifier are role files whose definitions flai generates, and the story role names the sub-agents it may hand work to: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1002 flai guard reads what the story's agent and its sub-agents may do from their role files, above a floor no file loosens: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1003 flai serve starts and resumes a story's agent on the events its story role's trigger names, with the role's auto_restarts under the manifest's: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1004 task_done runs the steps its story role's loop names, in an order flai check validates, with today's as the baseline: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1005 A project defines more than one story role and chooses which works a story, shown in flai role list, item_get, and the dashboard: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1006 Text that both a convention and the story role's prompts carry is kept once, in the convention or in the role's body: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1007 A project's own story role changes its story agent end to end with no flai release, and a runbook says how to change each part: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1091 A sub-agent role config the claude-code harness refuses is accepted by flai agent set, every strategic start then fails with no thread to the operator, and a story made meanwhile keeps the refused block after the default is fixed: a draft; finalize it. It waits on TH-1769 Plan for S-1091: seven tasks in five layers, forecast 3h, 1800 USD a week, and one solution to confirm.
- S-1092 Every host API story appends to the same last lines of writeTables, REQUIRED_METHODS, METHOD_RELEASES, and Examples, so each acceptance sends the next one back from validate on a rebase conflict: a draft; finalize it. It waits on TH-1770 Plan for S-1092: eight tasks in five layers, forecast 2h, 287.50 USD a week, and one solution to confirm.
- S-1093 TestAStorySentBackOnTheOperatorsReplyGetsItsAgentInItsSessionOnce fails in a close-out's integration tier: a second look starts the agent again for the same send back: a draft; finalize it.
- S-1094 A story blocked on a date keeps its in-progress lane until the date comes, so S-1014 holds one of two lanes for 16 days: a draft; finalize it.
- S-1095 A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists: a draft; finalize it.
- S-1096 Git state in the main checkout that stops a publish or a landing is put right only in a shell: a draft; finalize it.
- S-1097 flai serve's validate job checks a story with the host's own flai, not the manifest's flai.command, so a host behind the tree fails every story ticked with evidence: a draft; finalize it.
- S-1098 A tagged flai release whose workflow fails is raised to nobody: flai serve says only that the release is not published, and the host stays behind main: a draft; finalize it.
- S-1099 A story that adds a work-item front-matter field cannot use it on its own item before the flai that knows it is released: a draft; finalize it.
- S-1100 Confirming the orchestrator's allow recommendation on a permission thread refuses the write, since permission_prompt reads the confirmation's first word: a draft; finalize it.
- S-1101 flai serve's review state job rebases a story's branch before its cluster steps, and kluster.AtHead counts no deploy whose commit the rebase took out of the head's history, so a main commit that changes only wip/ redeploys the namespace in place: a draft; finalize it.
- S-1102 A story kept in review on a rebase's stop can still reach a send-back or a stall in three edge cases ADR-0401 leaves open: a draft; finalize it.

### 2026-12-30T13:03:27Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 3 in-progress lanes stand idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set where reminders go, a webhook, a shell command, or both, in the Reminders section of the dashboard's [Configuration › Features](/settings/features) page.

Each backlog story, in the pull order, and the decision it waits on:

- S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator: no cost of delay value.
- S-0998 Every prompt the story's agent gets is rendered from a baseline story role file, byte for byte as today: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-0999 A project adds to what its story's agent is told, per situation, below the marker, and flai role list, show, and definition cover the story role: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1000 The story role and sub-agent role files are changed like the board: flai upgrade treats them as the ADR decides, and a story that changes them is accepted by the operator alone: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1001 The explorer and the verifier are role files whose definitions flai generates, and the story role names the sub-agents it may hand work to: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1002 flai guard reads what the story's agent and its sub-agents may do from their role files, above a floor no file loosens: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1003 flai serve starts and resumes a story's agent on the events its story role's trigger names, with the role's auto_restarts under the manifest's: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1004 task_done runs the steps its story role's loop names, in an order flai check validates, with today's as the baseline: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1005 A project defines more than one story role and chooses which works a story, shown in flai role list, item_get, and the dashboard: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1006 Text that both a convention and the story role's prompts carry is kept once, in the convention or in the role's body: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1007 A project's own story role changes its story agent end to end with no flai release, and a runbook says how to change each part: held by `after`; the root of its chain is S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator (backlog).
- S-1091 A sub-agent role config the claude-code harness refuses is accepted by flai agent set, every strategic start then fails with no thread to the operator, and a story made meanwhile keeps the refused block after the default is fixed: a draft; finalize it. It waits on TH-1769 Plan for S-1091: seven tasks in five layers, forecast 3h, 1800 USD a week, and one solution to confirm.
- S-1092 Every host API story appends to the same last lines of writeTables, REQUIRED_METHODS, METHOD_RELEASES, and Examples, so each acceptance sends the next one back from validate on a rebase conflict: a draft; finalize it. It waits on TH-1770 Plan for S-1092: eight tasks in five layers, forecast 2h, 287.50 USD a week, and one solution to confirm.
- S-1094 A story blocked on a date keeps its in-progress lane until the date comes, so S-1014 holds one of two lanes for 16 days: a draft; finalize it. It waits on TH-1772 Plan for S-1094: five tasks in four layers, forecast 2h, 118 USD a week, and one solution to confirm.
- S-1095 A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists: a draft; finalize it. It waits on TH-1773 Plan for S-1095: four tasks in three layers, forecast 1h19m, 82 USD a week, and one solution to confirm.
- S-1096 Git state in the main checkout that stops a publish or a landing is put right only in a shell: a draft; finalize it.
- S-1097 flai serve's validate job checks a story with the host's own flai, not the manifest's flai.command, so a host behind the tree fails every story ticked with evidence: a draft; finalize it.
- S-1098 A tagged flai release whose workflow fails is raised to nobody: flai serve says only that the release is not published, and the host stays behind main: a draft; finalize it.
- S-1099 A story that adds a work-item front-matter field cannot use it on its own item before the flai that knows it is released: a draft; finalize it.
- S-1100 Confirming the orchestrator's allow recommendation on a permission thread refuses the write, since permission_prompt reads the confirmation's first word: a draft; finalize it.
- S-1101 flai serve's review state job rebases a story's branch before its cluster steps, and kluster.AtHead counts no deploy whose commit the rebase took out of the head's history, so a main commit that changes only wip/ redeploys the namespace in place: a draft; finalize it.
- S-1102 A story kept in review on a rebase's stop can still reach a send-back or a stall in three edge cases ADR-0401 leaves open: a draft; finalize it.

### 2026-12-30T13:28:29Z flai serve
Resolved: Every in-progress lane is taken, so the board is no longer starved.
