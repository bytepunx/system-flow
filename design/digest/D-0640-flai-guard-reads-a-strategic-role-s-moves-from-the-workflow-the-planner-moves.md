---
id: D-0640
title: "flai guard reads a strategic role's moves from the workflow: the planner moves only to the initial state, the orchestrator's promote_to_ready is a move into a state a commit transition enters, its acceptance a move only an acceptance may make, and the protected-write hold asks in any active state"
kind: decision
sources: [S-0749, T-3232, S-0755, T-3391]
topics: [flai, go, code, guard]
paths: [flai/internal/guard/guard.go, flai/internal/guard/guard_rules.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/roles.go, flai/cmd/guard.go, flai/internal/check/check_roles.go]
date: 2026-11-15
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0640 flai guard reads a strategic role's moves from the workflow: the planner moves only to the initial state, the orchestrator's promote_to_ready is a move into a state a commit transition enters, its acceptance a move only an acceptance may make, and the protected-write hold asks in any active state
