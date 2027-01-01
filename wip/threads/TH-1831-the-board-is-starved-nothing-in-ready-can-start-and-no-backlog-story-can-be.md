---
id: TH-1831
title: "The board is starved: nothing in ready can start and no backlog story can be promoted"
anchor:
  path: wip/kanban/board.md
status: resolved
participants: [flai serve]
created: 2027-01-01T01:16:29Z
updated: 2027-01-01T02:15:57Z
---

# TH-1831 The board is starved: nothing in ready can start and no backlog story can be promoted

On wip/kanban/board.md.

## Entries

### 2027-01-01T01:16:29Z flai serve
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
- S-1111 A rebase that applies cleanly can still leave two stories' identical imports duplicated, which only the close-out's svelte-check finds: a draft; finalize it. It waits on TH-1792 Plan for S-1111: four tasks in three layers, forecast 1h, 50 USD a week, and one solution to confirm.
- S-1114 The communication and documentation conventions describe the reader and give each writing rule its reason: a draft; finalize it. It waits on TH-1798 Plan for S-1114: three tasks one after another, forecast 37m, and a cost of delay input to set, 3h on the epic recommended.
- S-1115 Before review, a reader with none of the story's context reads what the story wrote for the operator and says what it understood: a draft; finalize it. It waits on TH-1799 Plan for S-1115: five tasks in three layers, forecast 52m, and one choice: read a thread entry cold before it is posted.
- S-1116 Research why agent prose is hard to follow for a reader arriving cold, and what makes Claude models write for one, with sources and a trial: a draft; finalize it.
- S-1118 A test tier fails a change that makes a domain of flai's code import one it may not: a draft; finalize it.
- S-1119 flai serve's forge pass is a package of its own, over a base package that holds what every pass of serve shares: a draft; finalize it.
- S-1120 What the host API promises is a package apart from the code that answers it, so flai serve no longer compiles every handler: a draft; finalize it.
- S-1121 Accepting a story is a package of its own with its tests, and flai accept only reads flags and prints: a draft; finalize it.
- S-1122 Starting, watching, stopping, and restarting an agent is a package of its own that flai serve's passes and roles call: a draft; finalize it.
- S-1123 The close-out's Go tests cover the domains a story changes and those that depend on them, real-git tests included, within a time limit: a draft; finalize it.
- S-1124 What flai dashboard, flai host, and flai mcp http do is in their domains with its tests, and the commands only read flags and print: a draft; finalize it.
- S-1125 The MCP server's tests check what each tool takes and answers, and the behaviour behind a tool is tested in its domain: a draft; finalize it.
- S-1126 flai serve's kluster jobs and checks runs are a package of their own: a draft; finalize it.
- S-1127 flai serve's close-out, rebase, and lane jobs and its merge queue pass are a package of their own: a draft; finalize it.
- S-1128 The strategic roles' runs leave flai serve for a package of their own, and serve only starts its parts and wires them together: a draft; finalize it.
- S-1129 Compare tests run, close-out time, holds, and send-backs in the weeks before and after flai's code was divided, and recommend what to divide next: a draft; finalize it.
- S-1131 The assistant doesn't have the ability to work on any file under design: a draft; finalize it. It waits on TH-1825 Plan for S-1131: six tasks in five layers, forecast 2h16m, and two questions: what the assistant may edit, and the cost of delay.

### 2027-01-01T01:53:29Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 1 in-progress lane stands idle.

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
- S-1111 A rebase that applies cleanly can still leave two stories' identical imports duplicated, which only the close-out's svelte-check finds: a draft; finalize it. It waits on TH-1792 Plan for S-1111: four tasks in three layers, forecast 1h, 50 USD a week, and one solution to confirm.
- S-1114 The communication and documentation conventions describe the reader and give each writing rule its reason: a draft; finalize it. It waits on TH-1798 Plan for S-1114: three tasks one after another, forecast 37m, and a cost of delay input to set, 3h on the epic recommended.
- S-1115 Before review, a reader with none of the story's context reads what the story wrote for the operator and says what it understood: a draft; finalize it. It waits on TH-1799 Plan for S-1115: five tasks in three layers, forecast 52m, and one choice: read a thread entry cold before it is posted.
- S-1116 Research why agent prose is hard to follow for a reader arriving cold, and what makes Claude models write for one, with sources and a trial: a draft; finalize it.
- S-1118 A test tier fails a change that makes a domain of flai's code import one it may not: a draft; finalize it.
- S-1119 flai serve's forge pass is a package of its own, over a base package that holds what every pass of serve shares: a draft; finalize it.
- S-1120 What the host API promises is a package apart from the code that answers it, so flai serve no longer compiles every handler: a draft; finalize it.
- S-1121 Accepting a story is a package of its own with its tests, and flai accept only reads flags and prints: a draft; finalize it.
- S-1122 Starting, watching, stopping, and restarting an agent is a package of its own that flai serve's passes and roles call: a draft; finalize it.
- S-1123 The close-out's Go tests cover the domains a story changes and those that depend on them, real-git tests included, within a time limit: a draft; finalize it.
- S-1124 What flai dashboard, flai host, and flai mcp http do is in their domains with its tests, and the commands only read flags and print: a draft; finalize it.
- S-1125 The MCP server's tests check what each tool takes and answers, and the behaviour behind a tool is tested in its domain: a draft; finalize it.
- S-1126 flai serve's kluster jobs and checks runs are a package of their own: a draft; finalize it.
- S-1127 flai serve's close-out, rebase, and lane jobs and its merge queue pass are a package of their own: a draft; finalize it.
- S-1128 The strategic roles' runs leave flai serve for a package of their own, and serve only starts its parts and wires them together: a draft; finalize it.
- S-1129 Compare tests run, close-out time, holds, and send-backs in the weeks before and after flai's code was divided, and recommend what to divide next: a draft; finalize it.
- S-1134 The delegate is a built-in role with its own agent settings, started by threads that await the operator and by a schedule: a draft; finalize it. It waits on TH-1834 The plan for building the delegate: seven tasks, and four choices the ADR leaves open.
- S-1135 Each class of decision the delegate makes is a setting of its own, on by default, that the operator turns off on its settings page: a draft; finalize it.
- S-1136 The delegate decides a thread with flai thread decide, which records the class, the choice, the reason, and the source as its own: a draft; finalize it.
- S-1137 The delegate waives criteria, answers permission prompts, and agrees to the acceptance of a story that changes a protected path: a draft; finalize it.
- S-1138 A question that needs a credential goes to the operator, an act only they can carry out waits for them, and no timeout confirms while the delegate is on: a draft; finalize it.
- S-1139 The operator's standing preferences are one document that the delegate reads on every run and cites: a draft; finalize it.
- S-1140 flai ledger lists what needs the operator, what was decided for them, and what is done, and flai thread overrule reverses a decision: a draft; finalize it. It waits on TH-1832 S-1140 should also wait for S-1137 and S-1138, whose output the ledger and the overrule read.
- S-1141 The dashboard has a page for the decision ledger, where the operator opens a line for detail and overrules it: a draft; finalize it.
- S-1142 A convention says how a decision is summed up for the operator, and flai refuses a summary that breaks it: a draft; finalize it.
- S-1143 flai stats reports how often the operator overrules the delegate in each class, and the dashboard shows it: a draft; finalize it.

### 2027-01-01T02:15:57Z flai serve
Resolved: Every in-progress lane is taken, so the board is no longer starved.
