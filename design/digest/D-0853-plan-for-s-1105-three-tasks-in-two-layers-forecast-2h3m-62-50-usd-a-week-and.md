---
id: D-0853
title: "Plan for S-1105: three tasks in two layers, forecast 2h3m, 62.50 USD a week, and one solution to confirm: Recommended: confirm the solution: flai serve takes close-out requests in a loop of their…"
kind: answer
sources: [TH-1785]
topics: [workflow, acceptance, flai, cli, go, code, all]
paths: [flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/statejob.go, flai/internal/serve/lane.go, flai/internal/serve/lane_test.go, flai/internal/serve/lane_land.go, flai/internal/serve/serve.go, flai/internal/serve/serve_test.go, flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/mcpserver/verify.go, flai/internal/mcpserver/verify_test.go, flai/cmd/mcp.go, flai/cmd/mcp_http.go, flai/cmd/verify.go, flai/cmd/verify_test.go, flai/cmd/accept_resolve.go, flai/cmd/accept_resolve_test.go, design/adrs/README.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/index.md, design/issues/I-0572-the-mcp-verify-tool-says-flai-serve-is-not-running-while-it-runs-and-the.md, design/issues/summary.md, flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/jobwait.go, flai/internal/serve/jobwait_test.go, flai/internal/serve/landsync.go, flai/internal/serve/landsync_test.go, flai/internal/serve/lane_land_test.go, flai/internal/serve/statejob_test.go, flai/internal/serve/suites_e2e_test.go, design/adrs/0430-the-asker-of-a-close-out-is-told-flai-serve-is-not-running-only-when-it-is-not.md, flai/cmd/accept.go, flai/internal/mcpserver/server.go, design/system/workflow.md]
date: 2026-12-31
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0853 Plan for S-1105: three tasks in two layers, forecast 2h3m, 62.50 USD a week, and one solution to confirm: Recommended: confirm the solution: flai serve takes close-out requests in a loop of their…

The operator, alex, answered TH-1785 at 2026-12-31T23:22:58Z.

What was asked:

```text
**Recommended:** confirm the solution below, and finalize S-1105 as planned. I-0572 recommends none, so the story asks for one before it is built.
```

The answer:

```text
**Recommended:** confirm the solution: flai serve takes close-out requests in a loop of their own, and a refusal says flai serve is not running only when it is not. Keep the three tasks, the figures, and the assumptions as planned.

**The likely cause is now measured.** The planner could not read flai serve's log, so I read `~/.flai/serve/serve.log` for that night:

- From 02:26:15 to 03:39:49 UTC on 2026-12-29 the lane's preflight finished 114 times, 34 to 51 seconds apart. Around the refused requests (02:48, 02:49, and 03:07) the gap was 39 to 50 seconds. An asker waits ten.
- The two close-outs that did start in that time each started within about a second of a preflight's end: S-1076's at 02:30:15 and S-1065's at 02:46:40. That is where the loop takes requests.

So whether a request was taken depended on when it was asked. T-4766 need not look for another cause. Its agent can cite these figures in the narrative.

**Why this solution:**

- **It restores the recorded rule.** ADR-0229 § 2 says flai serve looks for requests every second. In `look`, in `flai/internal/serve/verifyjob.go`, requests come last, after the lane's look and its preflight.
- **It has a precedent.** `klusterPass.start`, in `flai/internal/serve/kluster.go`, already takes kluster requests in a loop of their own.
- **The words are wrong today.** `closeout.Ask` never checks whether flai serve runs. The false answer sent S-1076's agent to run the close-out by hand.

**The plan fits the story:**

- T-4766 reproduces I-0572 in a test, as criterion 1 asks. T-4768 closes the issue, as criterion 2 asks.
- T-4766 names what the single loop kept safe, with a test for each and a run under `-race`. That covers the main risk, two jobs in one worktree.
- T-4766 and T-4767 share no file, and no touch is a folder.
- The forecast of 2h3m and the value of 62.50 USD a week are the figures `flai forecast` and `flai cod` give.

**Why this needs you:** ADR-0229 § 1 tells the asker that flai serve is not running whenever a request is not taken. T-4767 changes that by a new ADR, and the story's goal asks for a proposal before anything is built.

**What happens next:** S-1105 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so I finalize it once you confirm.

Source: design/adrs/0229-the-close-out-runs-as-a-flai-serve-job-the-story-s-agent-asks-for-with-the.md § Decision
```

Source: TH-1785.
