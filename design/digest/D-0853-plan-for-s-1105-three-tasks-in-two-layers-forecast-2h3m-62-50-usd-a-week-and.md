---
id: D-0853
title: "Plan for S-1105: three tasks in two layers, forecast 2h3m, 62.50 USD a week, and one solution to confirm: Recommended: confirm the solution: flai serve takes close-out requests in a loop of their…"
kind: answer
sources: [TH-1785, S-1105, I-0572]
topics: [workflow, acceptance, flai, cli, go, code, all]
paths: [flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/statejob.go, flai/internal/serve/lane.go, flai/internal/serve/lane_test.go, flai/internal/serve/lane_land.go, flai/internal/serve/serve.go, flai/internal/serve/serve_test.go, flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/mcpserver/verify.go, flai/internal/mcpserver/verify_test.go, flai/cmd/mcp.go, flai/cmd/mcp_http.go, flai/cmd/verify.go, flai/cmd/verify_test.go, flai/cmd/accept_resolve.go, flai/cmd/accept_resolve_test.go, design/adrs/README.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/index.md, design/issues/I-0572-the-mcp-verify-tool-says-flai-serve-is-not-running-while-it-runs-and-the.md, design/issues/summary.md, flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/jobwait.go, flai/internal/serve/jobwait_test.go, flai/internal/serve/landsync.go, flai/internal/serve/landsync_test.go, flai/internal/serve/lane_land_test.go, flai/internal/serve/statejob_test.go, flai/internal/serve/suites_e2e_test.go, design/adrs/0430-the-asker-of-a-close-out-is-told-flai-serve-is-not-running-only-when-it-is-not.md, flai/cmd/accept.go, flai/internal/mcpserver/server.go, design/system/workflow.md]
date: 2026-12-31
status: absorbed
absorbed_by: "design/adrs/0430-the-asker-of-a-close-out-is-told-flai-serve-is-not-running-only-when-it-is-not.md#decision"
asked_again: []
cited: []
---

# D-0853 Plan for S-1105: three tasks in two layers, forecast 2h3m, 62.50 USD a week, and one solution to confirm: Recommended: confirm the solution: flai serve takes close-out requests in a loop of their…

flai serve takes close-out requests in a loop of their own, and the asker is told that flai serve is not running only when it is not.

TH-1785 asked the operator to confirm this solution for I-0572, since ADR-0229 §1 gave one answer for every request not taken. The operator, alex, confirmed the orchestrator's recommendation at 2026-12-31T23:22:58Z:

> **Recommended:** confirm the solution: flai serve takes close-out requests in a loop of their own, and a refusal says flai serve is not running only when it is not.

**The cause.** flai serve took requests last in the one loop that also runs the validating lane's preflight. The orchestrator measured on TH-1785 that the preflight finished 114 times between 02:26:15Z and 03:39:49Z on 2026-12-29, 34 to 51 seconds apart, while an asker waits ten seconds. The false answer sent S-1076's agent to run its close-out by hand.

**What S-1105 built.** Requests have a loop of their own, which restores ADR-0229 §2. When a running flai serve still does not take a request, the answer names its process and says to ask again. [ADR-0430](../adrs/0430-the-asker-of-a-close-out-is-told-flai-serve-is-not-running-only-when-it-is-not.md) records the decision, and [flai-cli.md](../system/flai-cli.md#the-close-out-job) describes both loops.

**What the single loop had kept safe.** S-1105's first review found that a request could now be taken while flai serve's own look read git. So `askBehind` claims the story, and asks again whether a job or a request has it, before it writes flai serve's own rebase and resolve request.

Sources: TH-1785; the Decisions of S-1105 (`wip/archive/agents/S-1105.md`); I-0572.
