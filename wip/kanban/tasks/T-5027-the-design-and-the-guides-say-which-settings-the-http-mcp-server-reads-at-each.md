---
id: T-5027
type: task
nature: remediation
title: The design and the guides say which settings the HTTP MCP server reads at each call and which need a restart, and I-0591 is closed
status: backlog
parent: S-1162
owner: alex
created: 2027-01-02T11:31:59Z
updated: 2027-01-02T11:31:59Z
transitions: []
stream: S-1162
tags: [cli, docs]
touches: [design/system/strategic-agents.md, docs/operators/index.md, docs/users/flai.md, design/issues/I-0591-the-http-mcp-server-s-orchestrator-permission-checks-read-the-manifest-as-it.md, design/issues/summary.md]
after: [T-5025, T-5026]
---
# T-5027 The design and the guides say which settings the HTTP MCP server reads at each call and which need a restart, and I-0591 is closed

## Work

- `docs/operators/index.md`, § MCP over HTTP. The row "What it serves" says the server reads the main checkout when it starts, and to restart it after changing `system-flow.yaml`. Say what it reads at each call instead: the workflow file, the shared paths, and the orchestrator's permissions, order policy, and release policy. Say that any other change of `system-flow.yaml` still needs the restart. The row "What a run may call" speaks only of a permission turned off: say that one turned on holds at the next call too.
- `docs/users/flai.md`, § Serving agents over MCP: the same correction in the paragraph on what the server reads at each call. § The planner, the orchestrator, and the analyzer says only that `flai guard` reads the permissions at each call: add that flai's tools do.
- `design/system/strategic-agents.md`, § What the HTTP MCP server holds a run to (S-1086), and under The orchestrator, § Its permissions and the guard: say that the tools' own checks read the manifest at each call, as the judge and the guard do, and refuse the call while it cannot be read. Write each as a sentence of its own.

Then close the issue with `flai issue close I-0591 --reason`, the reason naming what fixed it. That writes `design/issues/summary.md` again.

It waits for T-5025 and T-5026, since it describes what they build and its reason names it.

## Done when

- No document says that a changed orchestrator permission, order policy, or release policy needs a restart of the MCP server.
- The operators guide says which settings still do.
- I-0591 is closed with a reason that names the fix, and `design/issues/summary.md` no longer lists it as open.
- `flai check --strict` and the markdown lint pass.

## Notes
