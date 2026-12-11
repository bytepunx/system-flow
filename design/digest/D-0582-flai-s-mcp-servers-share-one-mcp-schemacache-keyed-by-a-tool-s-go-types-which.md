---
id: D-0582
title: "flai's MCP servers share one mcp.SchemaCache keyed by a tool's Go types, which holds only while every cached tool's schema is its handler's types': a tool with a schema of its own is added with srv.AddTool, as permission_prompt is"
kind: decision
sources: [S-0721, T-3083, T-3085]
topics: [mcp, go, code, testing]
paths: [flai/internal/mcpserver/server.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/schema_cache_test.go, design/tech/go-libraries.md]
date: 2026-11-11
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0582 flai's MCP servers share one mcp.SchemaCache keyed by a tool's Go types, which holds only while every cached tool's schema is its handler's types': a tool with a schema of its own is added with srv.AddTool, as permission_prompt is
