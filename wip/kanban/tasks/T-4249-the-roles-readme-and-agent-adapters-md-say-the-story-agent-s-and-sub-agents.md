---
id: T-4249
type: task
nature: feature
title: The roles README and agent-adapters.md say the story agent's and sub-agents' grants come from their role files
status: backlog
parent: S-1002
owner: alex
created: 2026-12-17T21:13:15Z
updated: 2027-01-02T09:19:00Z
transitions: []
stream: S-1002
tags: [template]
touches: [design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/agent-adapters.md, design/system/flai-cli.md, template/CHANGELOG.md, docs/users/flai.md, docs/operators/index.md, design/system/strategic-agents.md]
after: [T-4248]
---
# T-4249 The roles README and agent-adapters.md say the story agent's and sub-agents' grants come from their role files

## Work

Write `## What the story's agent and its sub-agents may do` in the roles README and its template copy: the grants, the conditions, and the floor. Change `design/system/agent-adapters.md` § Today › The guard and the guard's lines in `design/system/flai-cli.md` to say the grants come from the files. Add a line under `## Unreleased` in `template/CHANGELOG.md`. Waits for T-4248, whose behaviour the text describes.

## Done when

- The documents describe what T-4248 built, and the markdown lint and `flai check --strict` pass.

## Notes
- Planner (planner-S-1002, 2026-12-29, revised 2026-12-31): say too
  - which copy the guard reads, the main branch's, so that an edit grants nothing until it is on main;
  - that a sub-agent with no role file, such as `general-purpose`, is held by the rules in Go;
  - that the HTTP MCP server judges a story's agent by the same file (ADR-0413), and its sub-agents' calls there as the agent's own.
- Planner (planner-S-1002, 2027-01-02): three documents are wrong once T-4248 lands, and are now among the touches. Correct these parts:
  - `docs/users/flai.md` § Sub-agents, which says what the guard refuses each agent. Say that the grants of a story's agent and of its sub-agents come from their role files. Name what the floor newly refuses a story's agent in a shell: `git push`, `flai push`, `flai release`, `flai accept`, `flai mcp`, and a line that takes the HTTP MCP server's bearer. Where the session holds a bearer, as in a container, that includes `env` and `printenv` with no name.
  - `docs/operators/index.md` § MCP over HTTP, the row "What a run may call", which says a story's agent "keeps its own".
  - `design/system/strategic-agents.md` § What the HTTP MCP server holds a run to (S-1086). It says that a story's agent "keeps the tools the guard leaves it", and that the role file comes from the main checkout. Its sentence on who is refused a shell line that takes either bearer leaves out a story's agent.
