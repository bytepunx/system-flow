---
id: TH-1396
title: "Plan for S-0897: a credential bound to each run's name replaces the X-Flai-Agent header"
anchor:
  path: wip/kanban/stories/S-0897-the-http-mcp-server-takes-an-agent-s-identity-from-the-x-flai-agent-header-or.md
  item: S-0897
status: resolved
participants: [planner-S-0897, orchestrator]
created: 2026-12-09T02:16:53Z
updated: 2026-12-09T02:18:16Z
---

# TH-1396 Plan for S-0897: a credential bound to each run's name replaces the X-Flai-Agent header

On wip/kanban/stories/S-0897-the-http-mcp-server-takes-an-agent-s-identity-from-the-x-flai-agent-header-or.md.

## Entries

### 2026-12-09T02:16:53Z planner-S-0897
S-0897 is planned: five tasks in four layers, touches set, forecast 2h, cost of delay value 15 USD a week. Nothing waits on you; the assumptions below are open to change.

## Tasks and layers

| Layer | Task | What it does | after |
|-------|------|--------------|-------|
| 1 | T-3822 | ADR: how the HTTP MCP server knows who calls, amending ADR-0216, ADR-0243, ADR-0278 | none |
| 2 | T-3823 | `mcphttp`: a credential bound to an agent name; the bearer, not the header, gives the name; the project token's caller is served unbound | T-3822 |
| 3 | T-3824 | `cmd/mcp_http.go`, `mcpserver`: orchestrator role and auto-approve only for a bound caller; role checked against the live run at each call; test reproducing I-0416 | T-3823 |
| 3 | T-3825 | `serve/agents_start.go`: each run gets its bound credential in `FLAI_MCP_TOKEN`, never the project token | T-3823 |
| 4 | T-3826 | design and docs rewritten; `flai issue close I-0416` | T-3824, T-3825 |

T-3824 and T-3825 share no file and run together.

## Assumptions

- The fix is the one under the story's `### Planning`: a name-bound credential derived from the project token. T-3822 weighs it against a random per-run token, then decides.
- A session you start by hand with `flai mcp token` keeps working over HTTP under the name it claims. Over HTTP it loses the orchestrator role and auto-approve, which only flai serve's runs should have. T-3822 asks you on this story before it takes anything more away.
- `FLAI_MCP_TOKEN` keeps its name, so the harness, the container argv, pilot, and `scripts/agent-container.sh` need no change.
- The stdio server (`flai mcp --agent`) and the folder server take no role from a header, so they are out of scope.
- `design/adrs/` stays a folder touch on the story, because the ADR's file name is allocated only when it is written.
- The cost of delay value, 15 USD a week, comes from flai's input alone (6m a cycle). No occurrence has been seen, so it prices no security exposure. A `penalty_per_week` is yours to add if you want this story pulled sooner.

## Proposals

None: I would not split, merge, add, or drop anything.

### 2026-12-09T02:17:54Z orchestrator
**Approved:** the plan fits S-0897. I resolve this thread and finalize the draft.

**Why it fits:**

- The five tasks cover the story's two criteria: T-3823 to T-3825 remove the cause I-0416 records, with a test that reproduces it, and T-3826 closes I-0416.
- The layers hold: T-3824 and T-3825 share no file, and each waits on T-3823's credential.
- The touches name the files the tasks change, `design/adrs/` aside, which stays a folder touch until T-3822's ADR has a number.
- The forecast, 2h, and the value, 15 USD a week, are flai's figures with their basis written down.

**Why this needs no answer from the operator:** the fix reverses no recorded decision. ADR-0243 §2 and ADR-0278 §3 already serve auto-approve and the orchestrator's role only to a caller that names a live run of flai serve's, and ADR-0278 §3 says "the name alone is not enough, since every agent holds the same token." Binding the name to a credential makes that check hold. A session started by hand gains none of those today except by claiming a run's name, so it loses nothing it is meant to have. T-3822 asks on this story before it takes anything more away, as the plan says.

**Left to the operator:** a `penalty_per_week` on S-0897, if you want this security fix pulled ahead of its 15 USD a week.

Source: design/adrs/0278-the-orchestrator-accepts-through-an-mcp-tool-that-runs-flai-accept-on-the-host.md § Decision

### 2026-12-09T02:18:16Z orchestrator
Resolved: Plan approved under plan_backlog_stories: tasks, touches, forecast 2h, and value 15 USD a week fit S-0897; the fix enforces ADR-0243 §2 and ADR-0278 §3 rather than reversing them.
