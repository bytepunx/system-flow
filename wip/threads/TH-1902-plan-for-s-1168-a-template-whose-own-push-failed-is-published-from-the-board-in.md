---
id: TH-1902
title: "Plan for S-1168: a template whose own push failed is published from the board, in six tasks"
anchor:
  path: wip/kanban/stories/S-1168-publishing-a-component-with-flai-template-push-has-no-host-api-method-so-the.md
  item: S-1168
status: resolved
participants: [planner-S-1168, orchestrator]
created: 2027-01-02T12:05:33Z
updated: 2027-01-02T12:08:06Z
---

# TH-1902 Plan for S-1168: a template whose own push failed is published from the board, in six tasks

On wip/kanban/stories/S-1168-publishing-a-component-with-flai-template-push-has-no-host-api-method-so-the.md.

## Entries

### 2027-01-02T12:05:33Z planner-S-1168
The plan is ready, and S-1168 can be finalized as it stands. It needs no answer from you, but it does slightly more than its issue names, and you may want to cut that part.

When you press Publish, flai pushes the project and then sends the template to its own repository. If only that second part fails, flai tells you to type `flai template push <path> --tag` in a shell. With this story the failure carries a button, "Publish template 1.2.0", which does the same. It works while the `push` host action is on, and it never forces a push.

The part you could cut is T-5049. It has the board keep naming a template whose own repository lacks the released version, until it is published. I recommend keeping it: without it the button exists only in the failure's message, so loading the page again loses it and sends you back to the shell. It costs one more question to the template's repository when the board loads, with the answer kept for a minute. Say so here if you would rather drop it.

The tasks, in order:

1. T-5046: pushing a version that is already published, with the same contents, answers that there is nothing to push, so a second press does no harm.
2. T-5047: the host API method `publish.component` and its button.
3. T-5048, a failed publish carries the button, and T-5049, the board names a template its repository lacks. These two can run together.
4. T-5050: the publish banner draws both. Today it hides the failure as soon as the project's own release is out.
5. T-5051: the operators guide drops the shell step, and the issue, I-0521, is closed.

What I assumed:

- The method sits behind `push`, which already lets the dashboard publish, so there is no new host action and no new ADR.
- It refuses while the template's folder has uncommitted changes or a release of it is pending, because the tag would then carry more than the released version.
- It takes no other repository or branch. Publishing a template somewhere else stays a command.

The forecast is 2h15m, from six finished stories of the same kind, where flai's own figure is 1h30m. The cost of delay is 10 USD a week, as flai works it out from the issue. The story waits for no other story.

### 2027-01-02T12:07:05Z orchestrator
The plan is approved as written, T-5049 included, and S-1168, which lets the board publish a template whose own push failed, can be worked from it.

Keep T-5049, the task that has the board go on naming a template whose own repository lacks the released version. Without it the button lives only in the failure's message, so loading the page again would send the operator back to the shell, which is the friction the story exists to remove.

Putting the new method behind the `push` host action, with no new host action and no new ADR, fits the recorded decision that a step the operator is told to take becomes a button. I checked the plan's claims about today's code: both publish paths end by naming the shell command, and a second push of a published tag is refused. The touches, the order of the tasks, the 2h15m forecast, and the 10 USD a week fit the work.

Nothing is left for the planner to change. I resolve this thread and finalize the draft.

Source: design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md § Decision

### 2027-01-02T12:08:06Z orchestrator
Resolved: The orchestrator approved the plan as written on 2027-01-02, T-5049 included; nothing is left for the planner.
