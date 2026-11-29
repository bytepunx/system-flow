---
id: D-0689
title: "A flai MCP tool a strategic role is granted under a permission needs more than its role files: its Gated and PlainGated rows in flai/internal/roles/conditions.go for flai check's roles.grant, the permission's refusal text in guard_refusals.go, and its refusal to a story's agent in the guard"
kind: decision
sources: [S-0845, T-3589]
topics: [flai, go, orchestration, code]
paths: [flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/call.go, design/workflows/roles/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/orchestrator.md]
date: 2026-11-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0689 A flai MCP tool a strategic role is granted under a permission needs more than its role files: its Gated and PlainGated rows in flai/internal/roles/conditions.go for flai check's roles.grant, the permission's refusal text in guard_refusals.go, and its refusal to a story's agent in the guard

S-0845 gave the orchestrator the MCP tool `resolve` under `accept_reviews` (ADR-0331). Its task T-3589 granted the tool in the orchestrator's role files, and its sub-agent stopped there. The story's agent recorded what was still missing, in its Decisions (`wip/archive/agents/S-0845.md`):

> T-3589's sub-agent left the guard's refusal of resolve to a story's agent, its accept_reviews refusal text, and flai check's roles.grant row for resolve undone, outside its touches; I added them (call.go, guard_refusals.go, roles/conditions.go and its test) and widened T-3589's touches.

So a task that grants a new MCP tool to a strategic role under a permission touches these files beside the three role files (`design/workflows/roles/<name>.md`, its template copy, and `flai/internal/roles/baseline/<name>.md`, D-0433):

- `flai/internal/roles/conditions.go`: a `Gated` row naming the tool and its permission, such as `{"resolve", AcceptReviews, ""}`, and the tool's name in `PlainGated`. Without them `flai check` reports `roles.grant` on a role file that names the tool. Its test is `conditions_test.go`.
- `flai/internal/guard/guard_refusals.go`: the refusal text that names the permission the call needs.
- `flai/internal/guard/call.go`: the guard's refusal of the tool to a story's agent.

The story also found where the limit was enforced before the fix: "T-3590's serve test passes on main too: flai serve already took a resolve request from any By. What used to stop the orchestrator was the CLI's refusal". A test of who may ask for a `flai serve` job therefore belongs with the CLI command or the guard, not with the serve job alone.

Source: the Decisions of wip/archive/agents/S-0845.md.
