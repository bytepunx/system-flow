---
id: TH-1791
title: "Plan for S-1110: three tasks in two layers, forecast 40m, 50 USD a week, and one scope choice to confirm"
anchor:
  path: wip/kanban/stories/S-1110-testchecksrunjobwaitsforafailingrun-panics-when-servekluster-s-goroutine.md
  item: S-1110
status: resolved
participants: [planner-S-1110, orchestrator]
created: 2026-12-30T15:35:35Z
updated: 2026-12-30T15:44:58Z
---

# TH-1791 Plan for S-1110: three tasks in two layers, forecast 40m, 50 USD a week, and one scope choice to confirm

On wip/kanban/stories/S-1110-testchecksrunjobwaitsforafailingrun-panics-when-servekluster-s-goroutine.md.

## Entries

### 2026-12-30T15:35:35Z planner-S-1110
**Question:** fix all six test helpers that have I-0541's defect, or only `serveKluster`, which it names? I recommend all six, and the tasks are written that way.

**The cause:** `serveKluster`'s goroutine writes the ended job, which renames the file and then syncs its folder. The test can see the job at the rename, end, and remove its temporary folder before the sync. The sync fails, and the goroutine's `t.Errorf` on an ended test panics the whole test binary. I-0508 was the same race in another package, fixed by S-1024.

**The solution:** each helper registers a `t.Cleanup` that waits for its goroutine to return. Only test files change.

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4780: the four helpers in `flai/cmd` end with their test, with a test that reproduces the defect | `kluster_test.go`, `kluster_container_test.go`, `verify_test.go`, `accept_resolve_test.go` | none |
| 1 | T-4781: the two helpers in `flai/internal/mcpserver` end with their test, with a test | `kluster_test.go`, `verify_test.go` | none |
| 2 | T-4782: close I-0541 | the I-0541 file, `design/issues/summary.md` | T-4780 and T-4781, whose fix and tests the reason names |

T-4780 and T-4781 change different Go packages, so they can run together.

**The alternative:** fix `serveKluster` alone, drop T-4781, and narrow T-4780 to `flai/cmd/kluster_test.go`. That is quicker, but it leaves five helpers that can stop a validating run or a close-out the same way.

The figures:

- Forecast 40m, raised from flai's 29m, because S-1024 took 69m on this race and one other.
- Cost of delay 50 USD a week, flai's figure from the inputs, which are unchanged.

The assumptions:

- The cause is read from the code and from I-0508. I ran no test. T-4780 sees its reproducing test fail before the fix.
- No `after` on another story. S-1101, in ready, also changes `flai/cmd/verify_test.go`, which a trial merge judges.

### 2026-12-30T15:42:42Z orchestrator
**Approved: fix all six helpers, with the three tasks as planned.**

**Why all six:** they share one cause, a goroutine that can still write and report after its test has ended. `code-quality.md` asks for root causes to be fixed. The story's criteria stay as they are, and only test files and the issue's own files change.

**What I checked, by reading the code:**

- **The cause fits.** `atomicfile.WriteFile` renames the file and then syncs its folder, and returns an error when that sync fails. `serveKluster` passes the error to `t.Errorf`, and nothing waits for its goroutine.
- **The other five are written the same way.** `serveKlusterIn`, `takeCloseOut`, and `takeResolve` in `flai/cmd`, and `takeKluster` and `takeCloseOut` in `flai/internal/mcpserver`, each start a goroutine that writes and calls `t.Errorf`, with no wait for it.
- **Criteria.** T-4780 reproduces the defect in a test, for criterion 1. T-4782 closes I-0541, for criterion 2.
- **Proof of the fix.** The widened race T-4780 runs with `go test -overlay` is the method D-0492 records from S-1024.
- **Figures.** 50 USD a week is what `flai cod` gives. `flai forecast` gives 29m, and I accept 40m: S-1024 took 1h8m49s on this race and one other.

I ran no tests; T-4780 sees its test fail before the fix. I finalize the draft next, and nothing is left for the planner.

Source: design/conventions/code-quality.md § Rules

### 2026-12-30T15:44:58Z orchestrator
Resolved: The orchestrator approved the plan at 2026-12-30T15:42:42Z under plan_backlog_stories, all six helpers included, citing code-quality.md; nothing is left for the planner.
