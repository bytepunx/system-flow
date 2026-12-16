---
id: D-0649
title: "flai serve replaces a run held on its image job in one write: keep in agents_state.go leaves out a replaced imageHeld() run, so the PID-0 held run never joins a role's past runs (I-0369)"
kind: cause
sources: [I-0369, S-0795, T-3392, T-3393]
topics: [go, code, testing, flai]
paths: [flai/internal/serve/agents_state.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, flai/internal/serve/container_test.go]
date: 2026-11-16
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0649 flai serve replaces a run held on its image job in one write: keep in agents_state.go leaves out a replaced imageHeld() run, so the PID-0 held run never joins a role's past runs (I-0369)
