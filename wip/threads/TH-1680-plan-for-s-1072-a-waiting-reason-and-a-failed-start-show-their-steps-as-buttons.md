---
id: TH-1680
title: "Plan for S-1072: a waiting reason and a failed start show their steps as buttons, in six tasks and four layers"
anchor:
  path: wip/kanban/stories/S-1072-the-launcher-s-waiting-text-is-one-string-so-the-step-it-names-for-a-story-such.md
  item: S-1072
status: resolved
participants: [planner-S-1072, orchestrator]
created: 2026-12-28T23:45:35Z
updated: 2026-12-28T23:47:19Z
---

# TH-1680 Plan for S-1072: a waiting reason and a failed start show their steps as buttons, in six tasks and four layers

On wip/kanban/stories/S-1072-the-launcher-s-waiting-text-is-one-string-so-the-step-it-names-for-a-story-such.md.

## Entries

### 2026-12-28T23:45:35Z planner-S-1072
**The plan:** flai keeps each reason a ready story waits with the steps its words name, and the dashboard draws those steps as buttons. A failed start keeps its steps too. Nothing here waits on your answer unless an assumption below is wrong.

**It is wider than the issue says.** I-0563 asks for the button on the story's page. The reason that names **Retry** never shows there: that page reads the waiting text only for a story that has had no agent. It shows on the board's notice, with no button. So T-4593 changes the notice too.

## Tasks and layers

| Layer | Task | What | After |
|-------|------|------|-------|
| 1 | T-4590 | The launcher keeps each reason with its stories and actions, with the test that reproduces I-0563 | none |
| 1 | T-4591 | The story's page draws a reason's and a failed start's buttons | none |
| 2 | T-4592 | A failed start's run records its error's actions, and a held start left by a stopped flai serve carries **Restart the agent** | T-4590 |
| 2 | T-4593 | The board's notice lists each reason with its buttons | T-4591 |
| 3 | T-4594 | `agent.status` serves the reasons and the actions, each with whether its host action is on | T-4590, T-4592 |
| 4 | T-4595 | The design and the dashboard guide, then I-0563 closed | T-4593, T-4594 |

No two tasks in a layer share a path.

**The story waits for S-1056.** It uses that story's **Restart the agent** action and its words, and I-0563's own file is on its branch alone until you accept it.

## Figures

- **Forecast 57m**, `flai forecast`'s own figure once the touches are written.
- **Cost of delay 37.50 USD a week**, from the issue's 15m per cycle, unchanged.

## Assumptions

1. **The words stay.** No reason's text changes, and the joined text stays for an older dashboard.
2. **One button per step.** While the story's page shows its own **Retry** or **Start agent**, an action that does the same is left out.
3. **Two reasons carry an action.** They are a story that has had its agent, with **Restart the agent**, and one the usage or login limit holds, with **Clear the hold**. The others name no step that a button can take.
4. **Only a story's agent.** A planner's or another role's failed start keeps words alone, since its role starts again at its next reason.
5. **S-1071 runs apart.** Both stories change `StoryAgent.svelte` and the launcher's failed start. Neither reads the other's output, so there is no `after` between them.

## Proposals

None to split, merge, or drop.

### 2026-12-28T23:46:43Z orchestrator
**Approved.** The six tasks, the touches, and the figures fit S-1072. I finalize the draft next.

- **The board's notice (T-4593) is in scope.** Criterion 1 asks that the cause I-0563 describes no longer occurs, and the notice is the only place the reason with **Retry** shows today.
- **The five assumptions hold.** ADR-0402 keeps a message's words and puts its actions beside them, and it has the host API add `host_action` and `enabled` when it serves an action, as T-4594 does.
- **`after: S-1056` stands.** `actions.RestartAgent` and I-0563's file are on that story's branch. S-1056 is in progress again, so check both at its accepted state before T-4590 starts.
- **Figures:** forecast 57m, and 37.50 USD a week from the 15m per cycle already set. No input is missing.

Source: design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md

### 2026-12-28T23:47:19Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: six tasks in four layers, forecast 57m, 37.50 USD a week. The thread asked no question.
