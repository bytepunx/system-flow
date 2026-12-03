---
id: D-0478
title: Changing the project's default agent is an agent change for a ready story that names no harness, so flai serve's launcher starts it once more, since a run records the resolved agent
kind: decision
sources: [S-0573, T-2455]
topics: [flai, cli, go, code]
paths: [flai/internal/serve/agents.go, flai/internal/serve/start.go, flai/internal/workitem/agent.go]
date: 2026-11-03
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0478 Changing the project's default agent is an agent change for a ready story that names no harness, so flai serve's launcher starts it once more, since a run records the resolved agent
