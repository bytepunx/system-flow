---
id: TH-1650
title: "The board is starved: nothing in ready can start and no backlog story can be promoted"
anchor:
  path: wip/kanban/board.md
status: resolved
participants: [flai serve]
created: 2026-12-26T00:04:49Z
updated: 2026-12-28T06:15:39Z
---

# TH-1650 The board is starved: nothing in ready can start and no backlog story can be promoted

On wip/kanban/board.md.

## Entries

### 2026-12-26T00:04:49Z flai serve
No story in ready can start, no backlog story can be promoted, and 1 in-progress lane stands idle. flai serve adds an entry here when the list below changes, at most once every 15 minutes, and resolves this thread once a story has been able to start, or be promoted, for 15 minutes.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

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
- S-1048 One module and one component turn every artifact ID the dashboard shows into a link to the item it names: a draft; finalize it.
- S-1049 flai's free text in LogText, action notices, and agent reasons links every artifact ID it names: a draft; finalize it.
- S-1050 The orchestrator's decisions, search snippets, inbox notes, acceptance blockers, block reasons, and the dashboard's own notices link the IDs they name: a draft; finalize it.
- S-1051 Rendered markdown and a document's front matter link every artifact ID they name, outside links and code: a draft; finalize it. It waits on TH-1598 Plan for S-1051, revisited: three tasks in two layers hold, forecast stays 40m, two wording changes proposed, cost of delay waits on TH-1583.
- S-1052 The board card, the merge queue, the publish banner, and the cancel and lane dialogs link every item ID they name: a draft; finalize it.
- S-1053 Threads, conversations, a story agent's waits, the review page, issue stories, and the ADR form link every ID they name, and a thread's or conversation's header is its permalink: a draft; finalize it.
- S-1054 The ops, host, design, settings, editor, and merge pages link every story ID they name: a draft; finalize it.
- S-1055 Every table on the charts page links each item ID it lists: a draft; finalize it.
- S-1061 The operator's reply on a thread on a story in review sends the story back to in-progress and starts its agent on the thread: a draft; finalize it. It waits on TH-1629 S-1061 stays a draft: it has no cost of delay value and no forecast delivery.
- S-1062 A thread whose question is answered and carried out is resolved: its agent resolves it, flai nudges it to, and flai resolves it at the move to review: a draft; finalize it. It waits on TH-1630 S-1062 stays a draft: it has no cost of delay value and no forecast delivery.
- S-1063 Any reply on a thread wakes the agent that owns it: the story's agent whatever state its story is in, and the orchestrator, planner, or role that opened it: a draft; finalize it. It waits on TH-1631 S-1063 stays a draft: it has no cost of delay value and no forecast delivery.
- S-1064 An agent ticks a criterion only once a check against the diff at the branch head finds it met, with evidence, and a criterion met in part stays unticked until it is met or waived: a draft; finalize it. It waits on TH-1632 S-1064 is not ready to finalize: it has no forecast delivery and no cost of delay value.
- S-1065 Story agents test the failure paths each criterion implies as well as its success path, and the planner and reviews name them: a draft; finalize it. It waits on TH-1633 S-1065 stays a draft: it has no forecast delivery and no cost of delay value.
- S-1066 The review page reads the story's blockers again, with no reload, when a thread on it is answered or resolved or the story changes, and resolves a blocking thread in place: a draft; finalize it. It waits on TH-1634 S-1066 stays a draft: it has no cost of delay value and no forecast delivery.
- S-1067 A story reaches review with no thread open on it, shows as awaiting the operator while one waits, and flai's send-back thread resolves when the story goes back to review, ending S-1029's deadlock: a draft; finalize it. It waits on TH-1635 S-1067 stays a draft: it has no cost of delay value and no forecast delivery, and its tasks leave out the board files and design docs.

### 2026-12-28T06:00:12Z flai serve
The list changed. No story in ready can start, no backlog story can be promoted, and 2 in-progress lanes stand idle.

This host has no reminder channel, so without one nothing reminds you of this thread off the dashboard. Set one in a shell on the host with `flai serve notify set --url <webhook>` or `flai serve notify set --command <command>`.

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
- S-1048 One module and one component turn every artifact ID the dashboard shows into a link to the item it names: a draft; finalize it.
- S-1049 flai's free text in LogText, action notices, and agent reasons links every artifact ID it names: a draft; finalize it.
- S-1050 The orchestrator's decisions, search snippets, inbox notes, acceptance blockers, block reasons, and the dashboard's own notices link the IDs they name: a draft; finalize it.
- S-1051 Rendered markdown and a document's front matter link every artifact ID they name, outside links and code: a draft; finalize it. It waits on TH-1598 Plan for S-1051, revisited: three tasks in two layers hold, forecast stays 40m, two wording changes proposed, cost of delay waits on TH-1583.
- S-1052 The board card, the merge queue, the publish banner, and the cancel and lane dialogs link every item ID they name: a draft; finalize it.
- S-1053 Threads, conversations, a story agent's waits, the review page, issue stories, and the ADR form link every ID they name, and a thread's or conversation's header is its permalink: a draft; finalize it.
- S-1054 The ops, host, design, settings, editor, and merge pages link every story ID they name: a draft; finalize it.
- S-1055 Every table on the charts page links each item ID it lists: a draft; finalize it.
- S-1061 The operator's reply on a thread on a story in review sends the story back to in-progress and starts its agent on the thread: a draft; finalize it. It waits on TH-1629 S-1061 stays a draft: it has no cost of delay value and no forecast delivery.
- S-1062 A thread whose question is answered and carried out is resolved: its agent resolves it, flai nudges it to, and flai resolves it at the move to review: a draft; finalize it. It waits on TH-1630 S-1062 stays a draft: it has no cost of delay value and no forecast delivery.
- S-1063 Any reply on a thread wakes the agent that owns it: the story's agent whatever state its story is in, and the orchestrator, planner, or role that opened it: a draft; finalize it. It waits on TH-1631 S-1063 stays a draft: it has no cost of delay value and no forecast delivery.
- S-1064 An agent ticks a criterion only once a check against the diff at the branch head finds it met, with evidence, and a criterion met in part stays unticked until it is met or waived: a draft; finalize it. It waits on TH-1632 S-1064 is not ready to finalize: it has no forecast delivery and no cost of delay value.
- S-1065 Story agents test the failure paths each criterion implies as well as its success path, and the planner and reviews name them: a draft; finalize it. It waits on TH-1633 S-1065 stays a draft: it has no forecast delivery and no cost of delay value.
- S-1066 The review page reads the story's blockers again, with no reload, when a thread on it is answered or resolved or the story changes, and resolves a blocking thread in place: a draft; finalize it. It waits on TH-1634 S-1066 stays a draft: it has no cost of delay value and no forecast delivery.
- S-1067 A story reaches review with no thread open on it, shows as awaiting the operator while one waits, and flai's send-back thread resolves when the story goes back to review, ending S-1029's deadlock: a draft; finalize it. It waits on TH-1635 S-1067 stays a draft: it has no cost of delay value and no forecast delivery, and its tasks leave out the board files and design docs.
- S-1068 Analyze the project and list the issues the report names: no forecast duration; no cost of delay value.

### 2026-12-28T06:15:39Z flai serve
Resolved: S-1068 Analyze the project and list the issues the report names in ready can start, so the board is no longer starved.
