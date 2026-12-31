---
id: T-4249
type: task
nature: feature
title: The roles README and agent-adapters.md say the story agent's and sub-agents' grants come from their role files
status: backlog
parent: S-1002
owner: alex
created: 2026-12-17T21:13:15Z
updated: 2026-12-31T23:03:54Z
transitions: []
stream: S-1002
tags: [template]
touches: [design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/agent-adapters.md, design/system/flai-cli.md, template/CHANGELOG.md]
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
