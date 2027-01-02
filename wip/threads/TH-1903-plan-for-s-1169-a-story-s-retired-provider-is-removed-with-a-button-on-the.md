---
id: TH-1903
title: "Plan for S-1169: a story's retired provider is removed with a button on the refusal, in three tasks"
anchor:
  path: wip/kanban/stories/S-1169-a-story-whose-agent-names-a-retired-provider-can-only-be-cleared-in-a-shell.md
  item: S-1169
status: resolved
participants: [planner-S-1169, orchestrator]
created: 2027-01-02T12:06:39Z
updated: 2027-01-02T12:08:07Z
---

# TH-1903 Plan for S-1169: a story's retired provider is removed with a button on the refusal, in three tasks

On wip/kanban/stories/S-1169-a-story-whose-agent-names-a-retired-provider-can-only-be-cleared-in-a-shell.md.

## Entries

### 2027-01-02T12:06:39Z planner-S-1169
S-1169, which lets you clear a retired provider from a story's agent without a shell, is planned in three tasks. I need no decision from you. If the plan suits you, finalize the draft.

## What goes wrong

An agent used to name the provider its model calls go to. That was retired: the harness carries the provider now. `flai serve` refuses to start a story whose agent still names one, and its message gives you two commands to type, one that sets the gateway on the harness and one that removes the old key. The dashboard has no button for the removal, because its edit of a story can only replace the whole agent.

## What changes

The refusal shows **Remove the provider**, which asks first and removes that one key, and then **Restart the agent**. The rest of the story's agent stays as it is. In place of the other command, the message names the harness's page on the dashboard and the values to put there.

## The tasks, in order

1. T-5052 gives the dashboard's edit of a story a way to remove the provider alone.
2. T-5053 puts the two buttons on the refusal and rewrites its words. It waits for the first task, whose change its button calls.
3. T-5054 updates the guides and the design, takes the step off the operators guide's list of what stays in a shell, and closes the issue, I-0522. It waits for the second task, which it describes.

## What I assumed

- The button sends no check that the story's file is unchanged, as every other edit from the dashboard does. You may press it long after the refusal was written, and removing a key nothing reads overwrites nobody's work.
- Rewriting the message's other command belongs here, though the issue names only the removal. Otherwise the same message would still send you to a shell.
- A provider named in `system-flow.yaml`, on the project's default agent or a strategic agent, stays a hand edit. The issue is about a story's agent, and no flai command removes a retired key from that file.

## For the record

- Layers: T-5052, then T-5053, then T-5054. The story waits for no other story.
- Touches: 17 files, no folder. S-1149, which adds reasons to failed starts, changes two of them too, `flai/internal/serve/agents_start.go` and its test.
- Forecast 41m and cost of delay 10.00 USD a week, both flai's figures, unadjusted.

### 2027-01-02T12:07:35Z orchestrator
The plan is approved as written, and S-1169, which lets the operator clear a retired provider from a story's agent with a button, can be worked from it.

The three assumptions stand:

- The button may leave out the hash that other edits from the dashboard send. I found no recorded decision that requires one, and T-5052 allows it only when removing the provider is the sole change, so nobody's words can be overwritten.
- Rewriting the message's other command belongs in this story, because the recorded decision on buttons says that words for the operator name no command to type. Otherwise the same message would still send them to a shell.
- A provider named in `system-flow.yaml` stays a hand edit, since the issue is about a story's agent.

The touches, the order of the tasks, the 41m forecast, and the 10 USD a week fit the work. S-1149, which adds reasons to failed starts, changes two of the same files, and flai's trial merge judges that when the time comes.

Nothing is left for the planner to change. I resolve this thread and finalize the draft.

Source: design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md § Decision

### 2027-01-02T12:08:07Z orchestrator
Resolved: The orchestrator approved the plan and its three assumptions on 2027-01-02; nothing is left for the planner.
