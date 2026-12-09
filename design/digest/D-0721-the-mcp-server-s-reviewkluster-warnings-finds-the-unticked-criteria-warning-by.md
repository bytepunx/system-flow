---
id: D-0721
title: "The MCP server's ReviewKluster.Warnings finds the unticked-criteria warning by its words, '<id> goes to ' and ' with unticked acceptance criteria (', so a change to criteria-ticked's warning text changes flai/internal/mcpserver/server.go too"
kind: decision
sources: [S-0906, T-3800]
topics: [flai, go, code, workflow, mcp]
paths: [flai/internal/mcpserver/server.go, flai/internal/workitem/rules.go]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0721 The MCP server's ReviewKluster.Warnings finds the unticked-criteria warning by its words, '<id> goes to ' and ' with unticked acceptance criteria (', so a change to criteria-ticked's warning text changes flai/internal/mcpserver/server.go too

S-0906, the fix of I-0403, made each move rule's text name the state the move goes to (D-0632). Its task T-3800 found code that reads one of those texts. From the narrative's Decisions (`wip/archive/agents/S-0906.md`):

> T-3800 also changes flai/internal/mcpserver/server.go: ReviewKluster.Warnings matched the unticked warning by the words 'goes to review', which a move into another state would no longer carry; it now matches '<id> goes to ' and ' with unticked acceptance criteria ('.

So the MCP server picks the `criteria-ticked` warning out of a move's warnings by its words, not by the rule's name. A story that rewords that warning in `flai/internal/workitem/rules.go` changes the match in `flai/internal/mcpserver/server.go` with it, or the warning stops being found. D-0634 is the like case of the acceptance preview's own rule names.

Source: S-0906's narrative, `wip/archive/agents/S-0906.md`, § Decisions (T-3800).
