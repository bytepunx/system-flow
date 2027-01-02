---
id: D-0865
title: A limit that a flai MCP tool states from a Go constant goes in the tool's description, built with fmt.Sprintf, and the argument's jsonschema text points there, since a struct tag cannot take a constant
kind: decision
sources: [S-1142]
topics: [mcp, flai, go, code]
paths: [flai/internal/mcpserver/thread_decide.go, flai/internal/threads/summary.go]
date: 2027-01-01
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0865 A limit that a flai MCP tool states from a Go constant goes in the tool's description, built with fmt.Sprintf, and the argument's jsonschema text points there, since a struct tag cannot take a constant

S-1142 had the MCP tool `thread_decide` state how many words a decision's verdict and reason may have. The limits are the constants `VerdictWords` and `ReasonWords` in `flai/internal/threads/summary.go`.

From S-1142's decisions:

> The limits stand in the description of the tool `thread_decide` and not in its two arguments' own descriptions, which point to it: those are struct tags, which cannot take a constant, and a number typed there would be the second copy T-4941 rules out.

So `threadDecideDescription` in `flai/internal/mcpserver/thread_decide.go` prints both constants with `fmt.Sprintf`. The `jsonschema` text of `verdict` and `reason` says "no more words than the tool's description allows". A later change of a constant then reaches the agent with no second edit.

Source: S-1142, in `wip/archive/agents/S-1142.md`.
