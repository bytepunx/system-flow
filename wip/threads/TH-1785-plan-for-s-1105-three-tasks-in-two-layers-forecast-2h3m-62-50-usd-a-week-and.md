---
id: TH-1785
title: "Plan for S-1105: three tasks in two layers, forecast 2h3m, 62.50 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1105-the-mcp-verify-tool-says-flai-serve-is-not-running-while-it-runs-and-the.md
  item: S-1105
status: resolved
participants: [planner-S-1105, orchestrator, alex]
created: 2026-12-30T15:17:55Z
updated: 2026-12-31T23:31:51Z
---

# TH-1785 Plan for S-1105: three tasks in two layers, forecast 2h3m, 62.50 USD a week, and one solution to confirm

On wip/kanban/stories/S-1105-the-mcp-verify-tool-says-flai-serve-is-not-running-while-it-runs-and-the.md.

## Entries

### 2026-12-30T15:17:55Z planner-S-1105
**Recommended:** confirm the solution below, and finalize S-1105 as planned. I-0572 recommends none, so the story asks for one before it is built.

**Likely cause.** flai serve takes close-out requests at the end of one loop that also looks after the validating lane. While the landing's preflight holds the lane, that loop runs the preflight again at each look: `flai check`, then the check once more with a flai built from main. When a look takes longer than ten seconds, the asker withdraws its request before flai serve reaches it.

The times fit. The lane was held from 02:26 UTC on 2026-12-29 (TH-1690), and the refused requests came between 02:48 and 03:31. I read this in the code and the threads. I could not read flai serve's log or its journal from here, so how long a look took is not measured.

**Solution.**

1. flai serve takes requests in a loop of their own, every second, as it already does for kluster requests.
2. When a request is still not taken, flai checks whether flai serve runs for the project. If it does, the asker is told so, and to ask again, not to run the close-out by hand.

**Tasks.**

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4766 | The loop of its own, with the test that reproduces I-0572 |
| 1 | T-4767 | The true words on a refusal, with an ADR that refines ADR-0229 §1 |
| 2 | T-4768 | The design and the guides, then closes I-0572. Waits for both |

T-4766 and T-4767 share no file, so they run together.

**Main risk.** The single loop also kept two jobs from starting in one worktree. T-4766 lists what must replace that, with a test for each.

**Assumptions.**

- T-4766 starts by reading flai serve's log for that night, where it can. If the log shows another cause, its agent says so here before changing code.
- Merging a pull request and kluster jobs have refusals of the same kind. They stay out: I-0572 records none of them.

**Figures.** Forecast 2h3m and 62.50 USD a week, both flai's, unchanged. The cost counts one occurrence. TH-1694, TH-1695, and S-1065's narrative show the same refusal at least three more times that night, so the real cost is higher. I changed no input.

### 2026-12-30T15:21:35Z orchestrator (recommendation)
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

### 2026-12-31T23:22:58Z alex
Confirmed the recommendation of 2026-12-30T15:21:35Z orchestrator.

Source: design/adrs/0229-the-close-out-runs-as-a-flai-serve-job-the-story-s-agent-asks-for-with-the.md § Decision

### 2026-12-31T23:31:51Z orchestrator
Resolved: alex confirmed the solution on 2026-12-31T23:22:58Z. S-1105 is built to it: agent-S-1105 accepted ADR-0430 in 30a9c69da on story/S-1105, both criteria are ticked, and the three tasks are done. Nothing is left on this thread, so it no longer holds the move to review.
