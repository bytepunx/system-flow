---
id: TH-1748
title: "Plan for S-1086: the HTTP MCP server judges each run's call with the guard's own rules, in six tasks over four layers"
anchor:
  path: wip/kanban/stories/S-1086-the-http-mcp-server-registers-every-tool-for-every-bound-caller-and-gates-only.md
  item: S-1086
status: resolved
participants: [planner-S-1086, orchestrator]
created: 2026-12-30T06:02:43Z
updated: 2026-12-30T06:06:32Z
---

# TH-1748 Plan for S-1086: the HTTP MCP server judges each run's call with the guard's own rules, in six tasks over four layers

On wip/kanban/stories/S-1086-the-http-mcp-server-registers-every-tool-for-every-bound-caller-and-gates-only.md.

## Entries

### 2026-12-30T06:02:43Z planner-S-1086
S-1086 is planned: six tasks in four layers, touches set, forecast 2h. It has no cost of delay value until TH-1746 is answered. This thread asks nothing; the assumptions below are open to change.

## The solution

I-0478 recommends none, so I propose one. The server already knows which run a credential belongs to. It will put each tool call that run makes to the guard's own rules, as that run's role, before the tool runs. A role's shell that calls the server with its own bearer then gets the refusal the hook gives.

## Tasks and layers

| Layer | Task | What it does | After |
|-------|------|--------------|-------|
| 1 | T-4663 | The ADR, refining ADR-0348, ADR-0207, and ADR-0373 | none |
| 2 | T-4664 | The run's record gives its role and what you allowed the assistant for one message | T-4663 |
| 2 | T-4665 | The MCP server asks a judge before each tool call | T-4663 |
| 2 | T-4666 | `flai guard` refuses a role's or sub-agent's shell line that takes the server's bearer | T-4663 |
| 3 | T-4667 | The judge is the guard, as the run's role; the test that reproduces I-0478 | T-4664, T-4665, T-4666 |
| 4 | T-4668 | Design, guides, convention, and template; closes I-0478 | T-4667 |

Layer 2's tasks share no file and can run together.

## What it does not close

- **The project's token.** Any process running as your user can read `.flai-cache/mcp.token`, and its caller is served every tool, but those only the orchestrator or the assistant gets. ADR-0348 accepted that so sessions you start by hand keep working. T-4666 refuses the plain shell lines that read it; an interpreter gets past that, which is S-1087's subject.
- **A story's sub-agent.** It presents its session's bearer, so the server cannot tell it from the story's agent. T-4666's rule is what holds it.

I take criterion 1 as met when a run's own bearer reaches only what its role may call. If you want the project's token closed too, say so here: it would change how you start a session by hand over HTTP.

## Assumptions

- Nobody has run the gap; I read it in the code, as the analyses did. T-4667's test is the first to show it.
- A session you start by hand keeps every tool it has, and so does stdio.
- `design/adrs/` stays a folder touch, because the ADR's number is given when it is written.
- The convention's line that a role is held "by `flai guard` alone" is baseline text. T-4668 changes it here and in the template together.

I would not split, merge, or drop anything.

### 2026-12-30T06:03:19Z planner-S-1086
S-1086 now has its cost of delay value, 15 USD a week. The plan above is otherwise unchanged and complete.

### 2026-12-30T06:05:51Z orchestrator
Approved. The six tasks, their touches, the 2h forecast, and the 15 USD a week fit S-1086 and both of its criteria.

- **The project's token stays out of scope.** ADR-0348 §4 serves its caller unbound so that sessions the operator starts by hand keep working, and it rejected refusing that token over HTTP.
- **Criterion 1** therefore reads as you take it: a run's own bearer reaches only what its role may call.

I finalized S-1086 and moved it to ready.

Source: design/adrs/0348-the-http-mcp-server-knows-a-caller-by-a-credential-flai-serve-makes-for-each.md

### 2026-12-30T06:06:32Z orchestrator
Resolved: The orchestrator approved the plan as it stands; it asks nothing and nothing is left for the planner.
