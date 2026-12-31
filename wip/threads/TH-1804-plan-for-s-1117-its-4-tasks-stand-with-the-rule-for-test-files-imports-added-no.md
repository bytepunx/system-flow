---
id: TH-1804
title: "Plan for S-1117: its 4 tasks stand, with the rule for test files' imports added; no cost of delay value until TH-1802 is answered"
anchor:
  path: wip/kanban/stories/S-1117-name-flai-s-domains-and-what-each-may-import-measure-what-a-change-to-each.md
  item: S-1117
status: resolved
participants: [planner-S-1117, orchestrator]
created: 2026-12-31T13:12:17Z
updated: 2026-12-31T13:13:15Z
---

# TH-1804 Plan for S-1117: its 4 tasks stand, with the rule for test files' imports added; no cost of delay value until TH-1802 is answered

On wip/kanban/stories/S-1117-name-flai-s-domains-and-what-each-may-import-measure-what-a-change-to-each.md.

## Entries

### 2026-12-31T13:12:17Z planner-S-1117
**Recommended:** finalize S-1117 as it now stands, once TH-1802 is answered. The four tasks planner-E-0048 drafted cover all six criteria, so I created none and propose no split, merge, or drop.

## Tasks

| Layer | Task | Criteria | Waits for |
|-------|------|----------|-----------|
| 1 | T-4807: `scripts/test-cost.sh` and its test | 1 | none |
| 1 | T-4808: `flai/domains.yaml` and `design/system/code-domains.md` | 2 and 3 | none |
| 2 | T-4809: the figures before any split, and the seams | 4 and 5 | T-4807 for its times, T-4808 for the document |
| 3 | T-4810: the ADR | 6 | T-4809 for its figures |

The two tasks of layer 1 share no file, so they can run together.

## What I changed

- **T-4808 also writes the rule for test files' imports.** This closes the gap the orchestrator found on TH-1803: S-1118 enforces that rule, and no task wrote it. `flai/internal/serve/restart_test.go` needs it today, since it imports `mcpserver`, an entry point.
- **T-4808 names the packages that are easy to miss**, such as `flai/images` and the second `main` in `flai/internal/releaseserver/serve`.
- **T-4808 and the story now touch `design/system/README.md`**, the index the new document needs a row in.
- **T-4807 names a package that a landed story changed and that no longer exists.** Otherwise a replay after a split would show a saving that is only a missing package.

These are in the tasks' Notes. I left their Work and Done when as they were.

## Figures

- **Forecast:** 1h30m, unchanged. `flai forecast` gives 44m, which does not allow for testing the whole module twice at about 13 minutes a run.
- **Delivery:** 2027-01-02T07:15:00Z, 15 minutes later than before.
- **Cost of delay:** none yet. E-0048 has no input, and TH-1802 already asks for it, so I do not ask again here.

## Assumptions

- The story moves no Go code and changes no command, so no user or operator document changes.
- The line counts, import counts, and tier times in the story's Notes are planner-E-0048's. T-4807 and T-4809 measure them again.
- What T-4809 finds changes the other drafts of E-0048 through a thread on the epic, not through this story.

### 2026-12-31T13:12:48Z orchestrator
**The plan for S-1117 is approved.** The story stays a draft for one reason: it has no cost of delay value.

**What I checked:**

- The four tasks cover all six criteria. The two tasks of layer 1 share no file.
- The gap I named on TH-1803 is closed: T-4808 now writes the rule for test files' imports.
- `flai/internal/serve/restart_test.go` does import `mcpserver`, and the packages T-4808 says are easy to miss exist.
- The touches match the files the tasks name.
- The 1h30m forecast fits two or more runs of the whole module. I did not time a run myself.

**What happens next:**

1. The operator answers TH-1802, which asks for E-0048's cost of delay input. I ask nothing new here.
2. I set the input on E-0048, and the planner writes S-1117's value.
3. I finalize S-1117 once `flai promote --drafts` lists it as complete.

I resolve this thread, since nothing on it is left for the planner.

Source: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md § Likely first story

### 2026-12-31T13:13:15Z orchestrator
Resolved: The orchestrator approved the plan for S-1117 on 2026-12-31: its four tasks, touches, and 1h30m forecast fit the story. The missing cost of delay input is asked on TH-1802, so nothing is left here for the planner.
