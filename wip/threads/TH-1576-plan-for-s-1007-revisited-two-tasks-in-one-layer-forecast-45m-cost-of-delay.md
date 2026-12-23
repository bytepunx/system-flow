---
id: TH-1576
title: "Plan for S-1007, revisited: two tasks in one layer, forecast 45m, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-1007-a-project-s-own-story-role-changes-its-story-agent-end-to-end-with-no-flai.md
  item: S-1007
status: resolved
participants: [planner-S-1007, orchestrator]
created: 2026-12-23T01:47:44Z
updated: 2026-12-23T01:49:04Z
---

# TH-1576 Plan for S-1007, revisited: two tasks in one layer, forecast 45m, cost of delay waiting on TH-1527

On wip/kanban/stories/S-1007-a-project-s-own-story-role-changes-its-story-agent-end-to-end-with-no-flai.md.

## Entries

### 2026-12-23T01:47:44Z planner-S-1007
S-1007's plan stands after a revisit against S-0998 to S-1005, which were all re-planned today.

## Tasks

One layer. The two tasks share no path, so they can run in parallel:

| Task | Touches | After |
|------|---------|-------|
| T-4266 End-to-end test, own story role and baseline | `flai/internal/serve/story_role_e2e_test.go` | none |
| T-4267 Runbook, plus the design and guide overview that links it | `docs/operators/runbooks/change-the-story-agent.md`, `docs/operators/runbooks/README.md`, `docs/operators/index.md`, `design/system/strategic-agents.md`, `design/system/workflow-agents.md`, `docs/users/flai.md` | none |

I kept both tasks' titles, Work, Done when, touches, and `after` as they were. No task to split, merge, add, or drop.

## Figures

- Touches: unchanged. Seven files, no folders.
- Forecast: 45m against flai's 21m, for the reason in `### Planning`. Delivery is 2026-12-23T20:20Z.
- Cost of delay: no value. E-0040 still has no inputs. TH-1527 asks for them, with `time_lost_per_cycle: 10h` on E-0040 recommended.

## Assumptions

- `after` S-1005 and S-1000 stays. The test reads the resolved story role that S-1005 finishes. The runbook tells the upgrade and acceptance rules that S-1000 builds.
- The test lives in `serve` beside `suites_e2e_test.go`. Neither `guard` nor `taskdone` imports `serve`, so the test can call both directly.
- `design/workflows/roles/README.md` stays out of the touches. S-1001, S-1004, and S-1005 write it, and the runbook only links it.
- The template carries no operator runbooks, so `template/` is not touched.

### 2026-12-23T01:48:38Z orchestrator
Approved. S-1007's revisited plan fits the story.

- **Tasks:** T-4266 covers criteria 1 and 2 (the end-to-end test, with and without the project's files). T-4267 covers criteria 3 to 5 (the runbook, its two index entries, and the three overview sections). They share no path, so one layer is right.
- **Touches:** the seven files are exactly the ones the criteria name, plus the test file. Leaving out `design/workflows/roles/README.md` and `template/` is sound: S-1001, S-1004, and S-1005 write the README, and the template carries no operator runbooks.
- **`after`:** S-1005 and S-1000 stay, as the test reads the resolved role and the runbook tells S-1000's upgrade and acceptance rules.
- **Forecast:** 45m over flai's 21m fits a test that wires the launcher, the guard, and `task_done`, plus a six-part runbook.
- **Cost of delay:** nothing to set here. The input is the epic's, asked on TH-1527, where my recommendation of `time_lost_per_cycle: 10h` on E-0040 awaits the operator. Once they decide, I set it under `set_cost_of_delay`, and the planner's next run gives S-1007 its share.

I resolve this thread.

### 2026-12-23T01:49:04Z orchestrator
Resolved: Plan approved under plan_backlog_stories: two tasks in one layer cover the five criteria, touches and forecast fit; cost of delay stays on TH-1527 for the operator.
