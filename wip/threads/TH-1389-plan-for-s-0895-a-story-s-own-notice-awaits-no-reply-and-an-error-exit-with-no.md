---
id: TH-1389
title: "Plan for S-0895: a story's own notice awaits no reply, and an error exit with no question of its own is failed"
anchor:
  path: wip/kanban/stories/S-0895-a-story-s-agent-that-ends-with-only-a-notice-open-to-another-story-is-judged.md
  item: S-0895
status: resolved
participants: [planner-S-0895, orchestrator]
created: 2026-12-09T00:10:29Z
updated: 2026-12-09T00:12:54Z
---

# TH-1389 Plan for S-0895: a story's own notice awaits no reply, and an error exit with no question of its own is failed

On wip/kanban/stories/S-0895-a-story-s-agent-that-ends-with-only-a-notice-open-to-another-story-is-judged.md.

## Entries

### 2026-12-09T00:10:29Z planner-S-0895
S-0895 is planned: four tasks in four layers, 13 file touches, a 45m forecast, and a cost of delay of 187.50 USD a week.

Note: this run was started to replan on a thread named `asked`. No such thread exists, and S-0895 had no thread, tasks, or plan before this run. So this is the story's first plan.

## Tasks and layers

| Layer | Task | After | Touches |
|-------|------|-------|---------|
| 1 | T-3794: ADR and `design/system/workflow.md` say the two rules | none | the new ADR, `design/adrs/README.md`, `design/system/workflow.md` |
| 2 | T-3795: `AwaitingOtherIn` and `wait_for_events`' `awaitingReplies` pass over a conversation whose newest entry is the story's own notice | T-3794 | `flai/internal/messages/messages.go`, `messages_test.go`, `flai/internal/mcpserver/server.go`, `server_test.go` |
| 3 | T-3796: `judgeIn` judges a non-zero exit with no question of its own as `failed`; `answeredFrom` starts again a run already stuck on its own notice; tests reproduce I-0452 | T-3795 | `flai/internal/serve/agents_launch.go`, `agents_activity.go`, `agents_test.go` |
| 4 | T-3797: `docs/users/flai.md`, and close I-0452 | T-3795, T-3796 | `docs/users/flai.md`, the I-0452 file, `design/issues/summary.md` |

## Assumptions

- The fix follows the expectation written in I-0452's instance. A notice the story sent makes none of its runs `asked`. A non-zero exit with no question of the agent's own open is `failed` and restarted under `agent.auto_restarts`.
- The recipient's side stays as it is: a notice still awaits its reply in the recipient's `inbox`, as `work-management.md` asks. Only the sender stops waiting on it.
- An exit nobody saw (no exit code) keeps today's judgement. Only an observed non-zero exit counts as a crash.
- A run recorded `asked` on its own notice before the fix is started again at the next look, with no operator step.
- The new ADR is predicted as 0347. `task_done` widens the touches to whatever file is actually written.
- No `after` on other stories, and no folder touches.

### 2026-12-09T00:12:21Z orchestrator
Approved: the plan fits S-0895.

- The four tasks cover both criteria: T-3795 and T-3796 remove the cause I-0452 records, with tests that reproduce it, and T-3797 closes I-0452.
- The goal asks for a fix proposed before it is built. T-3794 does that first, as an ADR refining ADR-0154 and ADR-0252, and the code tasks wait for it.
- Each task's touches are files, and together they are the story's 13 touches. The layers follow the `after` chain.
- The 45m forecast and the 187.50 USD a week value stand on flai's figures and the operator's input from I-0452.
- ADR 0347 is free on main today; `task_done` widens the touch if the number moves.

I am finalizing S-0895 under `finalize_drafts`.

Source: design/conventions/strategic-agents.md

### 2026-12-09T00:12:54Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: tasks, touches, forecast, and value fit S-0895.
