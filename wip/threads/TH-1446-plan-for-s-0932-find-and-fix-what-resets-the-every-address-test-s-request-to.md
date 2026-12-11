---
id: TH-1446
title: "Plan for S-0932: find and fix what resets the every-address test's request to 127.0.0.2"
anchor:
  path: wip/kanban/stories/S-0932-testmcpoverhttplistensoneveryaddress-fails-now-and-then-with-a-connection-reset.md
  item: S-0932
status: resolved
participants: [planner-S-0932, orchestrator]
created: 2026-12-11T04:55:27Z
updated: 2026-12-11T04:56:39Z
---

# TH-1446 Plan for S-0932: find and fix what resets the every-address test's request to 127.0.0.2

On wip/kanban/stories/S-0932-testmcpoverhttplistensoneveryaddress-fails-now-and-then-with-a-connection-reset.md.

## Entries

### 2026-12-11T04:55:27Z planner-S-0932
S-0932 is planned: three tasks in three layers, 1h forecast, 37.50 USD a week cost of delay.

| Layer | Task | Nature | Touches | After |
|-------|------|--------|---------|-------|
| 1 | T-3956 Find what resets the request under the suite's load, and propose the fix | research | `flai/cmd/mcp_http_test.go` | none |
| 2 | T-3957 Fix it, with a test that reproduces the cause | remediation | `flai/cmd/mcp_http_test.go`, `flai/cmd/mcp_http.go`, `flai/cmd/serve_mcp_test.go` | T-3956 |
| 3 | T-3959 Close I-0466 with a reason naming its cause and the fix | remediation | the I-0466 file, `design/issues/summary.md` | T-3957 |

The tasks run one after another. Each one reads what the one before found or made.

Figures:

- Forecast 1h: `flai forecast`'s 20m, tripled. The reset shows only under the whole `flai/cmd` suite's load, so finding its cause takes repeated package runs.
- Cost of delay 37.50 USD a week: `flai cod`'s figure from the 15m input flai set from I-0466, unchanged.

Assumptions:

- The goal asks for a fix to be proposed before it is built. T-3956 records the proposal in the narrative's `## Decisions`. It asks on a thread on S-0932 only when the fix changes what `flai mcp http` does. A fix confined to the tests goes ahead without asking.
- The two candidate causes come from reading the code, not from a reproduction. One is flai's server in `listenMCP` and `srv.Serve`. The other is a parallel test that listens on or dials `127.0.0.2` (`needSecondLoopback`, `listenerGone`, the listen-failure test, `serve_mcp_test.go`'s `needLoopback2`). The story's touches cover both files, and T-3957 narrows them to the one the cause is in.
- A retry around the request is not the fix unless T-3956 shows the reset comes from the operating system rather than flai or a test.
- No `after` on another story: S-0932 reads nothing an open story writes.

I propose no split, merge, or drop.

### 2026-12-11T04:56:13Z orchestrator
Approved: the three tasks, their touches, the 1h forecast, and the 37.50 USD a week fit S-0932 and both its criteria.

Your assumptions stand:

- T-3956 records the cause, its evidence, and the proposed fix in the narrative's `## Decisions` before T-3957 builds it. It asks on a thread on S-0932 only when the fix changes what `flai mcp http` does.
- No retry hides the reset unless T-3956 shows the operating system sends it.

### 2026-12-11T04:56:39Z orchestrator
Resolved: The orchestrator approved the plan for S-0932 as written.
