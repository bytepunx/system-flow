---
id: D-0571
title: "A flai/internal/mcpserver test passes the session and its overrides through mcpserver.Options and calls t.Parallel; it never sets the process environment or a package variable, and process_test.go fails one that does (I-0234)"
kind: decision
sources: [S-0684, I-0234, T-2904, T-2905, T-2906, T-2910, T-2915, S-0665, T-3079]
topics: [testing, go, mcp, code]
paths: [flai/internal/mcpserver, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/cmd/mcp.go, flai/cmd/mcp_http.go, flai/internal/mcpserver/stream_sections_test.go]
date: 2026-11-10
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0721]
---

# D-0571 A flai/internal/mcpserver test passes the session and its overrides through mcpserver.Options and calls t.Parallel; it never sets the process environment or a package variable, and process_test.go fails one that does (I-0234)
