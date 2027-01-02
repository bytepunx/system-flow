---
id: T-4980
type: task
nature: remediation
title: Wherever the dashboard says why a run could not be started, it draws the step kept to a shell, with its reason and Why
status: backlog
parent: S-1149
owner: alex
created: 2027-01-02T10:39:02Z
updated: 2027-01-02T10:39:02Z
transitions: []
stream: S-1149
tags: [flaiover, tests]
touches: [flaiover/src/lib/activity.ts, flaiover/src/lib/activity.test.ts, flaiover/src/lib/shellstep.ts, flaiover/src/lib/actions.ts, flaiover/src/lib/actions.test.ts, flaiover/src/lib/components/HostAgentNotice.svelte, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/ActivityView.svelte, flaiover/src/lib/components/ActivityView.svelte.test.ts, flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/AgentPage.svelte.test.ts, flaiover/src/routes/activity/+page.svelte, flaiover/src/routes/activity/activity.svelte.test.ts, flaiover/src/routes/workflow/assistant/+page.svelte, flaiover/src/routes/workflow/assistant/page.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4978]
---
# T-4980 Wherever the dashboard says why a run could not be started, it draws the step kept to a shell, with its reason and Why

## Work

It waits for T-4978, whose `shell` on a run, `{reason, guide}`, it reads. It can run beside the task on the assistant's turn, since they share no file.

- Add `shell` to the `AgentRun` type in `flaiover/src/lib/activity.ts`, untrusted as `actions` is, and read it with `shellStepOf` from `$lib/shellstep`, which drops one that names no guide.
- Draw it with `ShellStep.svelte` under the run's words, when the run is a failed one, in each place that says why it failed:
  - `HostAgentNotice`, on the board, and `StoryAgent`, on a story's page, under the run's buttons. `another` holds only when a button is really drawn there. It is words and a link, so a reader who may not write sees it too.
  - `ActivityView`, for a story with a narrative and one without.
  - the orchestrator's card in `routes/activity/+page.svelte`.
  - the Why column of `AgentPage`'s runs table, which the pages of the planner, the orchestrator, the analyzer, the story's agent, and every other role share, and of the runs table in `routes/workflow/assistant/+page.svelte`.
- A refused Retry leaves the same step on the refusal and on the run. `StoryAgent` and `ActivityView` draw it once.
- In `followAgent` in `$lib/actions.ts`, give a run that ends failed the step of the story's run, as `shell`, which `ActionButton` already draws.

The one-line texts, a tooltip and a card's dot, stay words alone.

In `design/system/flaiover-dashboard.md`, say where a failed run's step is drawn, in a paragraph of its own after **A refused start of an agent (S-1071)**, and bring inventory rows B43 and B45 in line. In `docs/users/flaiover.md`, add a paragraph after **A refused start of an agent.** that says what a failed run shows.

## Done when

- Component tests show the reason and **Why**, linking the guide's section, for a failed run that carries `shell`, in each place listed. They hold after the page is loaded again, with no refusal in hand. They fail on the code before the fix.
- Tests cover the other cases: a run from an older flai with no `shell`, a `shell` with no guide, and one that is not an object each draw no step and break nothing; a run that is working or answered draws none.
- Tests show a failed run with both a button and a step, and a refused Retry whose step is drawn once.
- A test shows an action button whose followed start fails later drawing the step under `Failed:`.
- No page shows a command to type, which `no-host-commands.test.ts` holds.
- `flai test` passes on the changed paths.

## Notes
