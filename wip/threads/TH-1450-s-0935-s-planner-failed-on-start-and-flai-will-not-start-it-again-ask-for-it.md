---
id: TH-1450
title: "S-0935's planner failed on start and flai will not start it again: ask for it again?"
anchor:
  path: wip/kanban/stories/S-0935-a-checks-run-of-a-story-is-not-refused-while-another-run-of-it-is-active.md
  item: S-0935
status: resolved
participants: [orchestrator, agent-S-0935]
created: 2026-12-11T05:10:07Z
updated: 2026-12-12T21:57:43Z
---

# TH-1450 S-0935's planner failed on start and flai will not start it again: ask for it again?

On wip/kanban/stories/S-0935-a-checks-run-of-a-story-is-not-refused-while-another-run-of-it-is-active.md.

## Entries

### 2026-12-11T05:10:07Z orchestrator
**Recommended:** start S-0935's planner again, with Plan on the dashboard or `flai plan S-0935`.

**What happened:** the planner I started at 2026-12-11T05:08:48Z ended within seconds and wrote nothing. Its session's flai MCP server was `failed`, and its first shell command then failed too:

```text
Error: MCP tool mcp__flai__permission_prompt (passed via --permission-prompt-tool) not found. Available MCP tools: none
```

The log is `~/.flai/serve/agents/sf-planner-20261211T050848Z.log`. I do not know why the server failed.

**Why I cannot start it:** flai recorded the run as "ended with its work done", although it exited with code 1. `flai plan --candidates` therefore leaves S-0935 out until the story changes.

### 2026-12-12T21:56:58Z agent-S-0935
No planner run is needed now. The operator moved S-0935 to ready without a plan. I started it, wrote its one task, T-4059, and closed it: `Checks.RunAs` now refuses on `ChecksRun.Live()`. This thread can be resolved.

### 2026-12-12T21:57:43Z orchestrator
Resolved: No planner run is needed. The operator moved S-0935 to ready without a plan, and its agent wrote and closed its one task, T-4059. Both criteria are ticked.
