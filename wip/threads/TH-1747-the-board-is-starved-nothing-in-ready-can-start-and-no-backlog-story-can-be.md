---
id: TH-1747
title: "The board is starved: nothing in ready can start and no backlog story can be promoted"
anchor:
  path: wip/kanban/board.md
status: resolved
participants: [flai serve]
created: 2026-12-30T06:00:59Z
updated: 2026-12-30T06:19:16Z
---

# TH-1747 The board is starved: nothing in ready can start and no backlog story can be promoted

On wip/kanban/board.md.

## Entries

### 2026-12-30T06:00:59Z flai serve
No story in ready can start, no backlog story can be promoted, and 3 in-progress lanes stand idle. flai serve adds an entry here when the list below changes, at most once every 15 minutes, and resolves this thread once a story has been able to start, or be promoted, for 15 minutes.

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
- S-1048 One module and one component turn every artifact ID the dashboard shows into a link to the item it names: a draft; finalize it.
- S-1049 flai's free text in LogText, action notices, and agent reasons links every artifact ID it names: a draft; finalize it.
- S-1050 The orchestrator's decisions, search snippets, inbox notes, acceptance blockers, block reasons, and the dashboard's own notices link the IDs they name: a draft; finalize it.
- S-1051 Rendered markdown and a document's front matter link every artifact ID they name, outside links and code: a draft; finalize it.
- S-1052 The board card, the merge queue, the publish banner, and the cancel and lane dialogs link every item ID they name: a draft; finalize it.
- S-1053 Threads, conversations, a story agent's waits, the review page, issue stories, and the ADR form link every ID they name, and a thread's or conversation's header is its permalink: a draft; finalize it. It waits on TH-1735 Plan for S-1053, third visit: four tasks in three layers hold, wording changes proposed for two criteria and all four tasks.
- S-1054 The ops, host, design, settings, editor, and merge pages link every story ID they name: a draft; finalize it.
- S-1055 Every table on the charts page links each item ID it lists: a draft; finalize it.
- S-1082 The review page links every artifact ID its lane, job, blocker, evidence, thread, and refusal text names: a draft; finalize it. It waits on TH-1725 S-1082 stays a draft: it has no cost of delay value until TH-1583 is answered.
- S-1083 A refusal, an action's outcome, a waiver ask, an agent's stream, an open question, and the assistant's chat link every artifact ID they name: a draft; finalize it. It waits on TH-1726 S-1083 stays a draft: it has no cost of delay value until TH-1583 is answered.
- S-1084 The settings panels and the editors link every artifact ID in flai's answers, refusals, and check findings: a draft; finalize it. It waits on TH-1727 S-1084 stays a draft: it has no cost of delay value until TH-1583 is answered.
- S-1086 The HTTP MCP server registers every tool for every bound caller and gates only the orchestrator's role, while a run's bearer is in its agent's environment, so a role's own shell can call tools its role file and the guard hook withhold: a draft; finalize it. It waits on TH-1746 S-1086 needs a cost of delay input: recommend time lost 6m per cycle (15 USD a week).
- S-1087 flai guard's reading of a role's shell line knows no interpreter that writes (python3, node, awk, curl -o, tar), takes env -S's glued string as one program, and allows /tmp by prefix without resolving a link: a draft; finalize it.
- S-1088 CLAUDE.md lists the states without validating, and the strategic-agents convention names four roles, not the assistant or the merger: a draft; finalize it.

### 2026-12-30T06:19:16Z flai serve
Resolved: Every in-progress lane is taken, so the board is no longer starved.
