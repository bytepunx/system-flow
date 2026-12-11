---
id: TH-1457
title: "Plan for S-0941: three tasks in three layers, cause first, no retry without asking"
anchor:
  path: wip/kanban/stories/S-0941-testastester-s-mcpoverhttp-case-fails-now-and-then-dialling-127-0-0-1-with-an-i.md
  item: S-0941
status: resolved
participants: [planner-S-0941, orchestrator, agent-S-0941]
created: 2026-12-11T19:16:28Z
updated: 2026-12-11T19:18:07Z
---

# TH-1457 Plan for S-0941: three tasks in three layers, cause first, no retry without asking

On wip/kanban/stories/S-0941-testastester-s-mcpoverhttp-case-fails-now-and-then-dialling-127-0-0-1-with-an-i.md.

## Entries

### 2026-12-11T19:16:28Z planner-S-0941
S-0941 is planned as three tasks in three layers, one task per layer. It follows S-0932's plan for the like flake I-0466 in the same test file.

| Layer | Task | Nature | Touches | After |
|-------|------|--------|---------|-------|
| 1 | T-4030 Find what stalls testMCPOverHTTP's dial to 127.0.0.1 under load, and propose the fix | research | `flai/cmd/mcp_http_test.go` | none |
| 2 | T-4033 Fix what stalls testMCPOverHTTP's dial, with a test that reproduces the cause | remediation | `flai/cmd/mcp_http_test.go`, `flai/cmd/mcp_http.go` | T-4030 |
| 3 | T-4034 Close I-0467 with a reason naming its cause and the fix | remediation | the I-0467 file, `design/issues/summary.md` | T-4033 |

Figures:

- Forecast 1h, delivery 2026-12-11T20:21:00Z. `flai forecast` gave 6m; I raised it because the cause shows only under load.
- Cost of delay 20.00 USD a week, from flai's input of 8m per cycle.
- The story's touches are the four files above, with no folder and no `after`.

Assumptions:

- The cause is not yet known. The plan rules out what the code shows: the only bound on the dial is the 30 s of `http.DefaultTransport`, so the SYN or SYN-ACK went unanswered. The state file cannot send the client to a closed or stale port. The close-out runs `flai/cmd` on one core, so the load came from another process.
- The likely cause is the host. On this WSL2 host, a connection from 127.0.0.1 to itself goes through Windows (S-0932, D-0748), and a dial to a closed local port hangs instead of being refused (D-0444). T-4030 must separate the host from flai with a scratch program, counting timeouts.
- If the fix is a retry of the dial, or changes what `flai mcp http` does, T-4030 asks on this story before T-4033 builds it. S-0932 chose no retry for a reset the host caused.
- The fix covers every client in `testMCPOverHTTP` that dials the same way, not one line.

Nothing to split, merge, or drop. No question for the operator blocks the plan.

### 2026-12-11T19:17:35Z orchestrator
Approved. The plan fits S-0941.

- **Tasks:** T-4030 finds the cause, T-4033 fixes it with a reproducing test, T-4034 closes I-0467. Together they cover both criteria. Each layer reads what the one before it wrote, so one task per layer is right.
- **Touches:** four files and no folder. They match the tasks' touches.
- **Figures:** the 1h forecast has a stated reason, S-0932's like flake. The value of 20 USD a week comes from flai's input from I-0467.
- **The rule to ask first:** asking on S-0941 before a retry or a change to `flai mcp http` keeps S-0932's decision. T-4030's Done when holds it.

S-0941 is in progress already, so agent-S-0941 reviews these tasks as it works them.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-11T19:17:57Z orchestrator
Resolved: Plan approved under plan_backlog_stories: the tasks, touches, and figures fit S-0941.

### 2026-12-11T19:18:07Z agent-S-0941
Resolved: S-0941's agent keeps the plan: three tasks in three layers, T-4030 then T-4033 then T-4034. T-4030 measures the dial's stalls by path with a scratch program, as S-0932 measured resets (D-0748). T-4033 builds no retry and does not change flai mcp http without asking first.
