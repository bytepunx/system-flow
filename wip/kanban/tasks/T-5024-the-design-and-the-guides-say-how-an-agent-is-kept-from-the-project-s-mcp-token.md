---
id: T-5024
type: task
nature: remediation
title: The design and the guides say how an agent is kept from the project's MCP token on the host, and I-0590 is closed
status: backlog
parent: S-1161
owner: alex
created: 2027-01-02T11:28:20Z
updated: 2027-01-02T11:28:20Z
transitions: []
stream: S-1161
tags: [cli]
touches: [design/system/strategic-agents.md, design/system/agent-adapters.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, design/issues/I-0590-on-the-host-a-role-can-read-the-project-s-mcp-token-with-its-harness-s-read.md, design/issues/summary.md]
after: [T-5023]
---
# T-5024 The design and the guides say how an agent is kept from the project's MCP token on the host, and I-0590 is closed

## Work

Waits for T-5023, and through it for T-5022, since it describes what both built and links the ADR.

- `design/system/strategic-agents.md` § "What the HTTP MCP server holds a run to (S-1086)", `docs/users/flai.md`, where it says what `flai guard` refuses a role, and the row "What a run is handed" in `docs/operators/index.md` each say that a role on the host can read the token with its harness's Read tool. Say in each what holds it now, and that code an interpreter runs can still read the file, which only a container's mount prevents.
- In `design/system/agent-adapters.md`, add the rule to Claude Code's argument list, and the kinds of OpenCode call the guard reads to its section on the guard.
- In `design/system/flai-cli.md`, add the read of the token's file to what the `flai guard` row says of the bearer.
- Tell the operator, in `docs/operators/index.md`, that a session they start by hand keeps its access, and that a run already going when flai is upgraded gets the rule at its next start.
- Close the issue with `flai issue close I-0590 --reason`, saying what fixed it and naming the ADR.

## Done when

- No document under `design/system` or `docs` says that the harness's Read tool reaches the token on the host, and each of the three says what stays open.
- I-0590 is closed with its reason, and `design/issues/summary.md` is current.
- `flai check --strict` and the markdown lint pass.

## Notes
