---
id: D-0443
title: A flai/internal/mcpserver test that sets a session environment variable runs as a parallel subtest of a serial parent through together, since the server reads the session from the environment
kind: decision
sources: [S-0548, T-2361, I-0234, S-0684]
topics: [testing, go, mcp, code]
paths: [flai/internal/mcpserver/server_test.go, flai/internal/mcpserver]
date: 2026-10-31
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0684, T-2904, T-2906, TH-0996]
---

# D-0443 A flai/internal/mcpserver test that sets a session environment variable runs as a parallel subtest of a serial parent through together, since the server reads the session from the environment
