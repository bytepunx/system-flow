---
id: T-5014
type: task
nature: improvement
title: Each agent's page, the activity page, and the assistant's chat draw a failed start's actions under its words, the guides say where the buttons are, and I-0530 is closed
status: backlog
parent: S-1157
owner: alex
created: 2027-01-02T11:16:14Z
updated: 2027-01-02T11:16:14Z
transitions: []
stream: S-1157
tags: [flaiover, tests, docs, issues]
touches: [flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/AgentPage.svelte.test.ts, flaiover/src/lib/components/ActivityView.svelte, flaiover/src/lib/components/ActivityView.svelte.test.ts, flaiover/src/routes/activity/+page.svelte, flaiover/src/routes/activity/activity.svelte.test.ts, flaiover/src/routes/workflow/assistant/+page.svelte, flaiover/src/routes/workflow/assistant/page.svelte.test.ts, flaiover/src/lib/assistant.ts, flaiover/src/lib/components/AssistantChat.svelte, flaiover/src/lib/components/AssistantChat.svelte.test.ts, design/components/flaiover/src/lib/components/AssistantChat.examples.json, design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/users/flaiover.md, docs/users/flai.md, docs/operators/index.md, design/issues/I-0530-the-image-refusals-carry-make-the-image-as-an-action-but-a-refused-agent-start.md, design/issues/summary.md]
after: [T-5012, T-5013]
---
# T-5014 Each agent's page, the activity page, and the assistant's chat draw a failed start's actions under its words, the guides say where the buttons are, and I-0530 is closed

## Work

It waits for T-5012, whose actions on a run and on a chat message it reads, and for T-5013, with which it shares two documents and the dashboard's tests, and which must be in before the issue is closed.

Read each run's and message's `actions` with `actionsOf`, and draw them with `Actions.svelte` under the words that name them:

- In the Why column of the runs table in `AgentPage.svelte`, which the pages of the planner, the orchestrator, the analyzer, and every other role share, and of the one in `routes/workflow/assistant/+page.svelte`. Draw them on the newest run alone, and only when it failed: an older run's step is past.
- On the orchestrator's card in `routes/activity/+page.svelte`.
- In `ActivityView.svelte`, for a story whose agent could not be started, with a narrative and without one. Leave out an action that repeats the row's **Retry**, as `StoryAgent.svelte` does.
- In `AssistantChat.svelte`, under a message by flai, and never under one of the operator's or the assistant's. Only the last message draws them. Add `actions` to `AssistantMessage` in `$lib/assistant.ts`, and an example to `AssistantChat.examples.json`.

S-1149 draws a step kept to a shell in the same places. When it is on main first, put the buttons above its step, as `StoryAgent.svelte` does.

Then bring the documents in line:

- `design/system/flai-cli.md`, `docs/users/flai.md`, and `docs/operators/index.md` each say that no thread, run record, or refusal passes **Make the image** on yet, and cite I-0530. Say in its place where the button shows.
- In `design/system/flaiover-dashboard.md`, add a paragraph of its own under **Actions a message carries** on where a failed start's actions are drawn. In `docs/users/flaiover.md`, add it under "A role's page" and "Assistant".

Last, close the issue with `flai issue close I-0530 --reason "<what fixed it>"`, naming the records that now carry the action and the tests that hold it.

## Done when

- Component tests show **Make the image** as a button under the words, in each place listed. They fail on the code before the change.
- Tests cover the other cases: a run or message from an older flai with no `actions`, `actions` that is not a list, a run that is working, and an older failed run under a newer one each draw no button.
- A test shows a story's row with both **Retry** and **Make the image**, and **Restart the agent** not drawn twice.
- `flai check --strict` passes on the component's examples.
- No page shows a command to type, which `no-host-commands.test.ts` holds.
- No document still cites I-0530 as open.
- I-0530 reads `status: closed` with the reason, and `design/issues/summary.md` no longer lists it.
- `flai test` passes on the changed paths.

## Notes
