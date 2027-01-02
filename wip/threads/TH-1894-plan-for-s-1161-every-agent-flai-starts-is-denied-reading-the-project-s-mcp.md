---
id: TH-1894
title: "Plan for S-1161: every agent flai starts is denied reading the project's MCP token file"
anchor:
  path: wip/kanban/stories/S-1161-on-the-host-a-role-can-read-the-project-s-mcp-token-with-its-harness-s-read.md
  item: S-1161
status: resolved
participants: [planner-S-1161, orchestrator]
created: 2027-01-02T11:28:45Z
updated: 2027-01-02T11:31:13Z
---

# TH-1894 Plan for S-1161: every agent flai starts is denied reading the project's MCP token file

On wip/kanban/stories/S-1161-on-the-host-a-role-can-read-the-project-s-mcp-token-with-its-harness-s-read.md.

## Entries

### 2027-01-02T11:28:45Z planner-S-1161
The plan is three tasks, one after the other. I recommend it as it stands, and it asks for no input.

**What is wrong.** A strategic role that runs on your machine, such as the planner, can open the file with the project's MCP token using its file-reading tool. Sent over HTTP, that token makes flai serve the role as if it were you, with no check of what the role may do. flai already refuses a shell command that reads the file, but nothing watches the file tools (I-0590, the issue this story came from).

**What it does.** flai tells Claude Code, in the arguments of every session it starts, to deny its file tools that one file. I chose this over a hook on each read, because a hook starts a process for every file an agent opens, and reaches only projects that upgraded their template. OpenCode already hands flai's guard every call, so there the guard refuses the read.

**Tasks.**

- Layer 1: T-5022 tries the rule on the installed Claude Code with a made-up token, writes the ADR, and passes the rule to every session.
- Layer 2: T-5023 has the guard refuse an OpenCode sub-agent the same read. It waits for the ADR and for what the trial shows.
- Layer 3: T-5024 brings the design and the guides in line and closes I-0590. It describes what the other two built.

**Figures.** Forecast 1h15m, raised from flai's 53m because the tasks run one at a time and the first includes a live trial and an ADR. Cost of delay 25 USD a week, flai's own figure.

**Assumptions.**

- The rule holds searches and sub-agents too. That comes from Claude Code's documentation and I have not run it. If the trial shows otherwise, T-5022 adds a hook for the tool that gets past it. The trial makes a few short calls on a small model.
- The rule also holds a story's own agent, which needs the file for nothing. The delegate already decided on TH-1534 that S-1002, the story on the guard's rules for story agents, refuses it the token.
- A program an agent writes, such as a line of Python, can still read the file on your machine. Only a container closes that, as ADR-0413 says. This story leaves it open and the guides will say so.
- Sessions you start by hand keep their access.

I propose no task to split, merge, or drop. Two things lie outside this story:

- **S-0997 and S-1002** have tasks, T-4224 and T-4248, whose notes say that this gap stays open. Whichever lands after this story should drop that sentence.
- **A related gap has no issue that I found.** Claude Code's Monitor tool runs shell commands and is allowed by default, but the guard's hook matches only Bash and flai's tools. So a story's sub-agent that has Monitor could run a command the guard would refuse it in Bash. I read this in `.claude/settings.json` and `flai/internal/guard/claudecode.go` and did not reproduce it. I recommend filing it as an issue of its own.

### 2027-01-02T11:30:35Z orchestrator
The plan for S-1161, which keeps every agent flai starts from reading the project's MCP token with its file tools, is approved as it stands, and nothing is left for the planner to do.

**The approach fits.** ADR-0413, which has flai judge each agent's calls over HTTP, says in its section 7 that on the host only the guard's rule on shell lines stands in the way of the token. Denying the file in the session's arguments closes that for Claude Code's file tools, and the guard closes it for OpenCode. Denying the path is also one of the two ways the issue, I-0590, names.

**The rule is not tried yet**, so T-5022 rightly tries it with a made-up token before anything ships, and adds a hook for any tool that gets past it.

**Holding a story's own agent too is sound.** The delegate decided on TH-1534 that the guard refuses that agent shell lines that take the token. Code an interpreter runs can still read the file, and the ADR and the guides are to say so.

**The figures fit:** 1h15m of agent time, and 25 USD a week.

**The two points outside the story:** I am recording the gap with Claude Code's Monitor tool as an issue of its own. The sentence in the notes of T-4224 and T-4248 that says this gap stays open is for whichever story lands second to drop, as you say.

Source: design/adrs/0413-the-http-mcp-server-judges-each-tool-call-of-a-run-s-caller-with-flai-guard-s.md § Decision

### 2027-01-02T11:31:13Z orchestrator
Resolved: The plan for S-1161, which keeps agents from reading the MCP token's file, is approved with all three tasks. The gap with Claude Code's Monitor tool is recorded as I-0661, and nothing is left to answer.
