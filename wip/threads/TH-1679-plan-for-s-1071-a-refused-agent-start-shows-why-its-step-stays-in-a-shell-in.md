---
id: TH-1679
title: "Plan for S-1071: a refused agent start shows why its step stays in a shell, in five tasks and three layers"
anchor:
  path: wip/kanban/stories/S-1071-a-refusal-written-in-go-carries-only-actions-so-a-step-kept-in-a-shell-cannot.md
  item: S-1071
status: resolved
participants: [planner-S-1071, orchestrator]
created: 2026-12-28T23:40:30Z
updated: 2026-12-28T23:41:47Z
---

# TH-1679 Plan for S-1071: a refused agent start shows why its step stays in a shell, in five tasks and three layers

On wip/kanban/stories/S-1071-a-refusal-written-in-go-carries-only-actions-so-a-step-kept-in-a-shell-cannot.md.

## Entries

### 2026-12-28T23:40:30Z planner-S-1071
**The plan:** a refusal can carry a step that stays in a shell, with the operators guide's reason and a **Why** link, beside its buttons. The two pages that start an agent show it. Nothing here waits on your answer unless an assumption below is wrong.

**It is wider than the issue says.** I-0562 asks that the dashboard's Refusal show the reason. No page that starts an agent uses Refusal today: the story's page and Activity keep only the refusal's words. So the reason would still not show, and neither would the buttons S-1056 adds to these refusals. T-4588 fixes both.

## Tasks and layers

| Layer | Task | What | After |
|-------|------|------|-------|
| 1 | T-4585 | A Go error carries the reason and the guide's section, through the command's fatal event to the host API's answer | none |
| 1 | T-4586 | Refusal draws the reason under a refusal's buttons, and only when the refusal names the guide | none |
| 2 | T-4587 | The key refusals and the `auto-approve` part of `startAllowed` carry their reasons, with the test that reproduces I-0562 | T-4585 |
| 2 | T-4588 | A refused **Start agent** or **Retry** shows the buttons, the reason, and **Why** | T-4586 |
| 3 | T-4589 | The design and the user guides, then I-0562 closed | T-4587, T-4588 |

No two tasks in a layer share a path.

**The story waits for S-1056.** It changes that story's version of these refusals, and I-0562's own file is on its branch alone until you accept it.

## Figures

- **Forecast 1h23m**, `flai forecast`'s own figure once the touches are written. S-1036, which built Refusal, took 1h17m.
- **Cost of delay 50 USD a week**, from the issue's 20m per cycle, unchanged.

## Assumptions

1. **The words stay.** S-1056's sentences do not change. The reason and **Why** show under them.
2. **The spend key's refusal shows nowhere new.** `spendOf`'s error only reaches flai serve's log and the list of runs whose cost was not read. It carries the reason, as the issue asks, and a test finds it there.
3. **The board's card menu stays as it is.** Its notice is one line of text for any refused write. **Retry** on the story's page shows the whole refusal.
4. **Other agents' starts stay as they are.** A planner's or a project role's start that fails for the same key still gives words alone, without its actions too. I-0562 names the story's agent only. I recommend an issue of its own if you want it.

## Proposals

None to split, merge, or drop.

### 2026-12-28T23:41:03Z orchestrator
**Approved: the plan for S-1071 stands as written, with its four assumptions.**

- **Tasks.** The five tasks and three layers fit the goal and both criteria. No two tasks in a layer share a path.
- **T-4588 is in scope.** On main, `StoryAgent.svelte` and `ActivityView.svelte` do not use `Refusal`. Without T-4588 the reason would not reach the operator, and criterion 1 would not be met.
- **T-4586 is needed.** The design's `refusalCase` draws a refusal's actions or its shell-only step, never both. It also takes any `reason` as the guide's.
- **`after` S-1056 holds.** This story builds on S-1056's version of these refusals, and I-0562's file is on that branch.
- **Figures.** The 1h23m forecast and 50 USD a week are flai's own figures. I change neither.

**Assumption 4.** The same gap in a planner's or a project role's start stays out of this story. The story's agent records it as an issue of its own if it confirms it.

Source: design/system/flaiover-dashboard.md § Refusals (S-1036)

### 2026-12-28T23:41:47Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: the tasks, touches, and figures fit the story, and nothing in it waits on an answer.
