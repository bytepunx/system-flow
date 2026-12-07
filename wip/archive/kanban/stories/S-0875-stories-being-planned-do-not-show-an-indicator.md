---
id: S-0875
type: story
nature: remediation
title: Stories being planned do not show an indicator
status: done
owner: alex
created: 2026-12-06T07:26:07Z
updated: 2026-12-06T08:12:07Z
transitions:
  - to: ready
    at: 2026-12-06T07:26:09Z
    by: alex
  - to: in-progress
    at: 2026-12-06T07:26:17Z
    by: agent-S-0875
  - to: review
    at: 2026-12-06T08:08:10Z
    by: agent-S-0875
  - to: done
    at: 2026-12-06T08:12:07Z
    by: orchestrator
tags: [dashboard, cli]
topics: [planning]
touches: [flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, design/system/flaiover-dashboard.md, design/system/strategic-agents.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, flaiover/src/routes/board/board.svelte.test.ts, flaiover/src/routes/api/host-agent/host-agent.test.ts]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2523
  priced_by: harness
  turns:
    - day: 2026-12-06
      ceremony: 1
      work: 88
  models:
    - model: claude-opus-5-5
      input: 226
      output: 41893
      cache_read: 25356605
      cache_write: 387637
      cost: 8.8057
  strategic:
    - kind: orchestrator
      seconds: 125
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 45
          output: 370
          cache_read: 1358506
          cache_write: 264340
          cost: 0.5331
        - model: claude-sonnet-5-5
          input: 4
          output: 40
          cache_read: 13204
          cache_write: 29608
          cost: 0.0355
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: alex
    at: 2026-12-06T07:26:07Z
  value: 37.5
  by: planner-S-0875
  at: 2026-12-06T07:32:25Z
forecast:
  duration: 1h30m
  delivery: 2026-12-06T09:00:00Z
  basis: Two small tasks run together, a Go fallback with its test and three doc edits and a board page test, about 50m, plus a close-out of about 30m to 45m, as S-0872 and S-0874's took.
  by: planner-S-0875
  at: 2026-12-06T07:32:25Z
---
# S-0875 Stories being planned do not show an indicator

## Goal

When a story is being planned, it should reflect that with a status icon. This should include stories in the backlog.

## Acceptance criteria
- [x] When a story or epic is being planned by the planner agent, it should display the assigned svg icon and pulsing dot

## Tasks
- T-3723 A built-in role whose file names no indicator shows the baseline's
- T-3724 The board draws the planner's dot on a backlog story and an epic it plans

## Notes

### Planning

Touches, and where each came from:

| Touch | Source |
|-------|--------|
| `flaiover/src`, `flai/cmd` | declared by the operator; kept as folders since a fix found while testing may land in a file no task names yet, such as `flaiover/src/routes/board/+page.svelte`, `flaiover/src/lib/indicators.ts`, or `flai/cmd/serve_actions.go` |
| `flai/internal/hostapi/hostapi.go`, `flai/internal/hostapi/hostapi_roles_test.go` | T-3723: `ProjectRoles` fills a built-in role whose file names no indicator with the baseline's |
| `design/system/flaiover-dashboard.md`, `design/workflows/roles/README.md`, `template/root/design/workflows/roles/README.md` | T-3723, design: the Agent indicators section and the roles READMEs say it |
| `flaiover/src/routes/board/board.svelte.test.ts`, `flaiover/src/routes/api/host-agent/host-agent.test.ts` | T-3724, layout: no page-level test feeds role runs to the board, the gap the explorer found |

`flai touches suggest` listed co-change paths such as `docs/users/flai-reference.md` and `flai/internal/mcpserver/server.go`. None is taken: the fix changes no command, flag, or MCP tool.

The explorer traced the path from the role file to the card: `roles.Parse`, `serve.RoleStates` and `roleRuns` (from `Plans`), `agent.status`, `/api/host-agent`, `roleRunsByItem`, `BoardCard`, `AgentDot`. Every hop is wired for stories and epics in every column, backlog included. Two causes remain: a project whose `planner.md` predates the `indicator` key (T-3723), and a host whose running `flai serve` or dashboard image predates S-0874 (flai 1.115.14, flaiover 0.65.13), which no code change fixes.

Forecast: `flai forecast` gave 8m, from 152 s per unit of size times size 3. Adjusted to 1h30m: size counts one criterion and two folder touches, which undercounts two tasks across Go, docs, the template, and flaiover, and a close-out alone took 27m to 46m on S-0870, S-0872, and S-0874. Delivery counts from the start at 07:27Z.

Cost of delay: 37.50 USD a week, as `flai cod` worked it from the operator's 15m lost per cycle at 150 USD an hour, one cycle a week. It stands as given.

No `after`: the story reads nothing from another open story.

### Accepted by the orchestrator

- Verified: e8b9fe07e2f31b99f5dc8994f06a5377546f15e5
- At: 2026-12-06T08:12:07Z

Verdict: S-0875 meets its one acceptance criterion; no convention breach; close-out passed every step at e8b9fe0.
- 1: flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flaiover/src/routes/api/host-agent/host-agent.test.ts, flaiover/src/routes/board/board.svelte.test.ts, design/system/flaiover-dashboard.md, design/system/strategic-agents.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md
