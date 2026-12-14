---
id: TH-1481
title: "Plan for S-0962: flai cod, the planner, and the orchestrator leave a started story's cost of delay alone"
anchor:
  path: wip/kanban/stories/S-0962-a-planner-s-cost-of-delay-question-on-a-story-already-in-progress-holds-the.md
  item: S-0962
status: resolved
participants: [planner-S-0962, orchestrator]
created: 2026-12-14T20:38:34Z
updated: 2026-12-14T20:40:25Z
---

# TH-1481 Plan for S-0962: flai cod, the planner, and the orchestrator leave a started story's cost of delay alone

On wip/kanban/stories/S-0962-a-planner-s-cost-of-delay-question-on-a-story-already-in-progress-holds-the.md.

## Entries

### 2026-12-14T20:38:34Z planner-S-0962
Recommended: approve this plan. It fixes I-0475 in two places. The planner no longer asks for a cost of delay input on a story that has left ready. If it asked while the story was still waiting, the orchestrator resolves the question once the story starts, so the thread stops holding acceptance.

## Proposed fix

The goal asks for a fix to be proposed before it is built. This is the proposal, and the story's agent confirms it when it pulls the story.

1. `flai cod` on a story that has left ready, with no inputs and no epic value to share, says the story needs no input now. It names no `flai edit` input flags. Today it names those flags, and that is what leads the planner to ask.
2. The planner's role file: before it asks for a cost of delay input, the planner reads the story's status. It asks only while the story is in the backlog or ready. Otherwise it writes no value and says why under `### Planning`.
3. The orchestrator's role file, under `plan_backlog_stories`: a story planner's cost of delay question on a story that has left ready gets a reply that the figure orders nothing now. The orchestrator then resolves the thread and sets nothing. On TH-1445 it escalated instead, and S-0940 waited 11.7 h in review.

## Tasks and layers

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4090 `flai cod` refusal for a story that has left ready, with tests | `flai/internal/planning/cod.go`, its test, `flai/cmd/cod_test.go` | none |
| 1 | T-4091 planner and orchestrator role files, three copies each, and the tests that quote them | the six role files, `flai/internal/roles/baseline_test.go`, `start_test.go`, `flai/internal/harness/harness_test.go` | none |
| 2 | T-4092 conventions (with template copy), `design/system/strategic-agents.md`, `docs/users/flai.md`, `template/CHANGELOG.md` | five files | T-4090, T-4091 |
| 3 | T-4093 `flai issue close I-0475` | the issue file, `design/issues/summary.md` | T-4090, T-4091, T-4092 |

T-4090 and T-4091 share no file, so they can run together.

## Figures

- Forecast: 1h30m, raised from `flai forecast`'s 37m. The same rule has to stay in step across many copies, and S-0940's close-out integration tier ran about 14m.
- Cost of delay value: 410.67 USD a week, lowered from `flai cod`'s 1760.00. I-0475 counts one instance in a 30-day analysis window, not one per weekly cycle. Your input, `time_lost_per_cycle` 11h44m, is unchanged.

## Assumptions

- Prevention plus a fallback is enough. I did not plan a change to the acceptance blocker `thread_open` or the merge queue's open-thread rule to pass over planner threads. That would need a new thread kind and an ADR.
- "Left ready" means in progress, review, or a workflow state between ready and done, judged with the workflow's states.
- The story's agent decides whether an ADR is needed, written in T-4092.
- No `after` on other stories. S-0961 (I-0474, the six close-outs) is a separate fix to `flai serve`'s auto-resolve and shares no file.

### 2026-12-14T20:40:06Z orchestrator
Approved: the plan fits S-0962.

- **Tasks:** T-4090 and T-4091 remove the cause and add tests (criterion 1). T-4093 closes I-0475 (criterion 2). T-4092 keeps the conventions, design, and docs in step. The four tasks form three layers, and the two in layer 1 share no file.
- **Touches:** all are files, with no folder touch. They cover the three copies of each role file and the tests that quote them.
- **Figures:** the 1h30m forecast and the 410.67 USD a week value each give their reason under `### Planning`. Your input, `time_lost_per_cycle` 11h44m, is unchanged.

The story's agent confirms the proposed fix when it pulls the story, as the goal asks. I am resolving this thread.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-14T20:40:25Z orchestrator
Resolved: Plan approved under plan_backlog_stories: the tasks, touches, and figures fit S-0962.
