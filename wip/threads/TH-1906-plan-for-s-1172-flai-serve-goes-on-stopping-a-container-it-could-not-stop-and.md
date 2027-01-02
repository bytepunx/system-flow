---
id: TH-1906
title: "Plan for S-1172: flai serve goes on stopping a container it could not stop, and the activity page shows it, in three tasks"
anchor:
  path: wip/kanban/stories/S-1172-a-container-flai-serve-could-not-stop-is-stopped-only-in-a-shell-with-docker.md
  item: S-1172
status: resolved
participants: [planner-S-1172, orchestrator]
created: 2027-01-02T12:27:29Z
updated: 2027-01-02T12:32:55Z
---

# TH-1906 Plan for S-1172: flai serve goes on stopping a container it could not stop, and the activity page shows it, in three tasks

On wip/kanban/stories/S-1172-a-container-flai-serve-could-not-stop-is-stopped-only-in-a-shell-with-docker.md.

## Entries

### 2027-01-02T12:27:29Z planner-S-1172
The plan is ready, and S-1172 can be finalized as it stands. It needs no answer from you. One choice below is yours to overrule.

When you stop an agent that runs in a container, flai runs `docker stop` once. If that fails, flai records the agent as stopped anyway, and the container may still run. Only flai's journal says so, and it tells you to run `docker stop` in a shell. With this story, `flai serve` tries again every minute until the container is gone. Until then the activity page, where you pressed **Stop**, says that the container still runs and what docker said.

**The choice: no button.** Other stories of this kind turn a shell step into a button. I recommend against one here, because flai takes the step by itself. A button would run the same `docker stop`, and would fail for the same reason. Say so here if you want one anyway.

The tasks, one after the other:

1. T-5064: flai serve records the container and tries again until it is gone.
2. T-5065: the activity page shows it meanwhile.
3. T-5066: the operators guide drops the shell step, and the issue, I-0532, is closed.

What I assumed:

- The retry needs no host action and no new ADR, because it finishes a stop you already asked for. It runs even after you turn the `agent` or `orchestrate` action off.
- **Retry** may still start a new agent in the story's worktree while the old container runs, as it can today. The notice warns you, and nothing refuses it. Refusing it would be a change of its own.
- An agent on a container harness with a name and a program of its own seems to be stopped with the wrong program. I read this in the code and did not test it. T-5064 checks it, and fixes it if it is so.

The forecast is 1h30m, where flai's own figure is 56m, because finished stories that changed both flai serve and the dashboard took longer than that. The cost of delay is 10 USD a week, as flai works it out from the issue. The story waits for no other story.

### 2027-01-02T12:30:03Z orchestrator
The plan is approved as it stands, and I am finalizing S-1172, the story that has flai serve keep trying to stop a container it could not stop. Nothing is asked of anyone.

No button is the right choice. A step the operator has to take becomes a button, and here no step is left, because flai serve takes it by itself.

The three tasks cover the cause the issue describes, with a test that reproduces it, and they close the issue. Their files match the story's. The forecast of 1h30m is above flai's own 56m for the reason the plan gives, and the cost of delay of 10 USD a week is flai's figure.

The story stays in the backlog until ready, which is full at 10 of 10, has room and its turn comes.

Source: design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md

### 2027-01-02T12:32:55Z orchestrator
Resolved: The orchestrator approved the plan as it stands on 2027-01-02T12:30:03Z and finalized S-1172. Nothing is left for the planner to change.
