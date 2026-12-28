---
id: TH-1681
title: "Plan for S-1073: a send-back whose agent cannot be started carries the step that starts it, in four tasks and four layers"
anchor:
  path: wip/kanban/stories/S-1073-storyagentcanrun-s-reasons-tell-the-operator-to-run-flai-serve-enable-agent-and.md
  item: S-1073
status: resolved
participants: [planner-S-1073, orchestrator]
created: 2026-12-28T23:49:46Z
updated: 2026-12-28T23:51:49Z
---

# TH-1681 Plan for S-1073: a send-back whose agent cannot be started carries the step that starts it, in four tasks and four layers

On wip/kanban/stories/S-1073-storyagentcanrun-s-reasons-tell-the-operator-to-run-flai-serve-enable-agent-and.md.

## Entries

### 2026-12-28T23:49:46Z planner-S-1073
**The plan:** `StoryAgentCanRun` answers its reason with **Turn on agent** or **Restart the agent** in place of a command, and the send-back's thread shows that reason with the button. Nothing here waits on your answer unless an assumption below is wrong.

**The reasons reach no refusal today.** I-0564 says the callers show them to you. They write them only in a job's log, or in a log line. You see the send-back's thread, which says it is for the story's agent. While the agent host action is off, or you stopped that agent, `flai serve` starts no agent on the thread, and the thread does not say so. So the plan puts the reason and its button there.

## Tasks and layers

| Layer | Task | What | After |
|-------|------|------|-------|
| 1 | T-4596 | `StoryAgentCanRun` answers an error with its action. S-1047's guard reads such reasons, which is the test that reproduces I-0564 | none |
| 2 | T-4597 | The send-backs of the Rebase and resolve job and of the validating lane's job give the reason and its button | T-4596 |
| 3 | T-4598 | The send-back of `flai accept --lane` does the same | T-4596, T-4597 |
| 4 | T-4599 | The design and the guides, then I-0564 closed | T-4597, T-4598 |

They run one after another: the first two change one Go package, and the third calls a function the second writes.

**The story waits for S-1056.** It uses that story's **Restart the agent** action, and I-0564's own file is on its branch alone until you accept it. S-1056 is now named by three open stories, S-1071, S-1072, and this one, so `flai check` notes it as a hub. This story does need its change.

## Figures

- **Forecast 44m**, `flai forecast`'s own figure once the touches are written.
- **Cost of delay 12.50 USD a week**, from the issue's 5m per cycle, unchanged.

## Assumptions

1. **The lane's job is in scope.** The issue names two callers. The validating lane's job is a third and shows the same reasons.
2. **The agent's step comes first.** The thread shows it before **Rebase and resolve**, which helps only once the story is back in review.
3. **Two reasons keep their commands.** Starting `flai serve` and serving the project again are rows of the operators guide's shell list.
4. **Other send-backs stay as they are.** A failed close-out, a state job outside the lane, and an acceptance without `--lane` never ask whether the agent can start.
5. **The merger's reasons stay as they are.** `MergerCanRun` names only commands of the shell list, and the widened guard reads it too.

## Proposals

None to split, merge, or drop.

### 2026-12-28T23:51:13Z orchestrator
**Approved.** The four tasks in four layers, the touches, the 44m forecast, and the 12.50 USD a week fit S-1073, and all five assumptions hold.

- **The lane's job is in scope.** It gives the operator the same reasons through the same function, so criterion 1 is not met without it.
- **The button belongs on the send-back's thread.** ADR-0402 § 2 puts a send-back's actions on its thread entry, and flai writes that entry, so the dashboard draws them.
- **The two commands that stay are allowed.** Starting flai serve and `flai serve project add` each have a row in the operators guide's shell list (`docs/operators/index.md`), as ADR-0402 § 3 asks.
- **`after` S-1056 is right.** `actions.RestartAgent` and I-0564's file are on its branch and not yet on main.

**For S-1073's agent:** S-1056 is back in progress and may still change. Check `actions.RestartAgent` and `hostActionOff` as they landed before T-4596, as that task says.

I finalize the draft next. It then waits in the backlog until S-1056 is done.

Source: design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md § 3. The words beside an action

### 2026-12-28T23:51:49Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: tasks T-4596 to T-4599, the touches, and the figures fit S-1073, and nothing was asked.
