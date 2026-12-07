---
id: D-0516
title: "A flai/cmd test that expects an agent start to be refused names harness: command with no command set, since an agent naming no harness now falls back to claude-code and would exec the host's real claude"
kind: decision
sources: [S-0587, T-2582]
topics: [flai, cli, go, testing]
paths: [flai/cmd/serve_actions_test.go, flai/internal/serve/harness.go]
date: 2026-11-07
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0516 A flai/cmd test that expects an agent start to be refused names harness: command with no command set, since an agent naming no harness now falls back to claude-code and would exec the host's real claude
