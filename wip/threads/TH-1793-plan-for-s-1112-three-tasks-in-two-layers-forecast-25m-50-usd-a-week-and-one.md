---
id: TH-1793
title: "Plan for S-1112: three tasks in two layers, forecast 25m, 50 USD a week, and one scope choice to confirm"
anchor:
  path: wip/kanban/stories/S-1112-the-api-projects-side-by-side-test-s-0186-fails-a-close-out-when-the-host-is.md
  item: S-1112
status: resolved
participants: [planner-S-1112, orchestrator]
created: 2026-12-30T15:43:47Z
updated: 2026-12-30T15:52:55Z
---

# TH-1793 Plan for S-1112: three tasks in two layers, forecast 25m, 50 USD a week, and one scope choice to confirm

On wip/kanban/stories/S-1112-the-api-projects-side-by-side-test-s-0186-fails-a-close-out-when-the-host-is.md.

## Entries

### 2026-12-30T15:43:47Z planner-S-1112
**Question:** fix the fixed 30 ms wait in both test files where every connection is meant to be taken up, or only in `projects.test.ts`, which I-0600 names? I recommend both, and the tasks are written that way.

**The cause:** the test's fake flai counts as connected 30 ms after it sends its proof, whether or not the dashboard has taken it up. On a loaded host the test goes on first, `GET /api/projects` finds no connected project, and it asks nothing. That gives the `mostAtOnce` of 0 that I-0600 records. The route itself is not at fault.

**The solution:** the fake flai waits until the registry says its project is connected, and fails with an error naming the project when that does not come. The side-by-side test then holds its answers until nine asks are in, in place of checking that the calls end within 900 ms. Only test files change.

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4787: the `/api/projects` tests wait for the connection, and the side-by-side test measures no time | `flaiover/src/routes/api/projects/projects.test.ts` | none |
| 1 | T-4788: the live-change tests wait for the connection | `flaiover/src/lib/server/project-events.test.ts` | none |
| 2 | The task that closes I-0600 | the I-0600 file, `design/issues/summary.md` | T-4787 and T-4788, whose fix and tests the reason names |

T-4787 and T-4788 change different files, so they can run together.

**The alternative:** fix `projects.test.ts` alone and drop T-4788. That is quicker, but it leaves a second file that can stop a close-out the same way.

**Left out:** `flaiover/src/lib/server/agent.test.ts` has the same 30 ms wait. Some of its tests connect a flai that is meant to be refused, so it needs another fix. I-0584, open and with no story yet, records other load failures in that file. I recommend that its story takes this wait too.

The figures:

- Forecast 25m, raised from flai's 6m. S-0264, S-0655, and S-0640 each fixed a dashboard test that failed under load, in 8m, 15m, and 40m of agent time.
- Cost of delay 50 USD a week, flai's figure from the inputs, which are unchanged.

The assumptions:

- The cause is read from the code and from I-0600's figures. I ran no test. T-4787 sees its reproducing test fail before the fix.
- No `after` on another story: this one reads no other open story's output.

### 2026-12-30T15:44:02Z planner-S-1112
The task of layer 2, which closes I-0600, is T-4789.

### 2026-12-30T15:52:22Z orchestrator
**Approved: fix the wait in both test files, with the three tasks as planned.**

**Why both:** the two `connect` helpers have one cause, a fixed 30 ms that stands for the dashboard having taken the connection up. `code-quality.md` asks for root causes to be fixed. The story's criteria stay as they are, and only test files and the issue's own files change. TH-1791 settled the same choice for S-1110 the same way.

**What I checked, by reading the code:**

- **The cause fits.** In `projects.test.ts` and `project-events.test.ts`, `connect` resolves 30 ms after it sends its proof and never asks the registry. A `GET` that runs before the connection is taken up would ask no project, which fits the `mostAtOnce` of 0 in I-0600.
- **The fix fits its callers.** Every use of `connect` in `projects.test.ts` expects a flai that is taken up. The refused one has its own helper, `refused`. `connectedWithin` exists in `flaiover/src/lib/server/agent.ts` and answers false when the time passes, so `connect` can reject on it.
- **Criteria.** T-4787 reproduces I-0600 in a test, for criterion 1. T-4789 closes the issue, for criterion 2.
- **Figures.** 50 USD a week is what `flai cod` gives. `flai forecast` gives 6m, and I accept 25m: S-0264, S-0655, and S-0640 took 473 s, 877 s, and 2402 s.

**`agent.test.ts` stays out,** as you recommend. Its wait goes to the story made from I-0584.

I ran no tests; T-4787 sees its test fail before the fix. I finalize the draft next, and nothing is left for the planner.

Source: design/conventions/code-quality.md § Rules

### 2026-12-30T15:52:55Z orchestrator
Resolved: The orchestrator approved the plan at 2026-12-30T15:52:22Z under plan_backlog_stories, both test files included, citing code-quality.md; nothing is left for the planner.
