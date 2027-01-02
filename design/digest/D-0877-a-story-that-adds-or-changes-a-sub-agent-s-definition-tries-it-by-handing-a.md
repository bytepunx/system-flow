---
id: D-0877
title: A story that adds or changes a sub-agent's definition tries it by handing a general-purpose sub-agent the definition's body and model, since a session offers only the definitions that were there when it began
kind: decision
sources: [S-1115, T-4801]
topics: [delegation, testing, workflow]
paths: [".claude/agents/cold-reader.md", template/root/.claude/agents/cold-reader.md]
date: 2027-01-02
status: active
absorbed_by: ""
asked_again: []
cited: [S-0997]
---

# D-0877 A story that adds or changes a sub-agent's definition tries it by handing a general-purpose sub-agent the definition's body and model, since a session offers only the definitions that were there when it began

S-1115 added the cold reader, a sub-agent defined in `.claude/agents/cold-reader.md`, and its last task, T-4801, had to run it. The story's own session could not offer it. From its Decisions (`wip/archive/agents/S-1115.md`):

> This session began before `.claude/agents/cold-reader.md` was written and does not offer `cold-reader`, so a general-purpose sub-agent on `sonnet` was given the definition's body and the report.

It did the same for its second read, after the close-out had passed. The trial was worth its cost, about 24,000 tokens and less than ten seconds a run, because the first run showed a fault in the definition. It had asked the reader to name anything it was given beside the text, so the reader opened by saying that this was no cold read: Claude Code had given it `CLAUDE.md`, memory notes, and a git status. The definition now has the reader name only what the message that starts it adds. [agent-context.md](../system/agent-context.md) says what the harness gives a sub-agent.

So a definition that tells a sub-agent to judge or report what it was given has to except what the harness adds to every start.

The stand-in tries the prompt and the model, not the `tools` line: a `general-purpose` sub-agent has every tool, and `flai guard` does not take it for a read-only one. That limit is the curator's remark, from [agent-adapters.md](../system/agent-adapters.md), and not the story's.

Sources: S-1115 (`wip/archive/agents/S-1115.md`, Decisions), T-4801.
