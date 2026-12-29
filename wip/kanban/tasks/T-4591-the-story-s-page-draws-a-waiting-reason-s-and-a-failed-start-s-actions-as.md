---
id: T-4591
type: task
nature: remediation
title: The story's page draws a waiting reason's and a failed start's actions as buttons under their words
status: done
parent: S-1072
owner: alex
created: 2026-12-28T23:44:06Z
updated: 2026-12-29T08:22:33Z
transitions:
  - to: ready
    at: 2026-12-29T08:10:17Z
    by: system-flow
  - to: in-progress
    at: 2026-12-29T08:10:18Z
    by: system-flow
  - to: done
    at: 2026-12-29T08:22:33Z
    by: agent-S-1072
stream: S-1072
tags: [dashboard]
touches: [flaiover/src/lib/activity.ts, flaiover/src/lib/activity.test.ts, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts]
usage:
  source: log
  seconds: 735
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 100
      output: 5585
      cache_read: 1037840
      cache_write: 76702
      cost: 0.7913
---
# T-4591 The story's page draws a waiting reason's and a failed start's actions as buttons under their words

## Work

`StoryAgent.svelte` splits `state.waiting` on "; " and takes the first piece that names the story. It does so only for a story with no agent run, so the reason `tried` gives never shows there.

The shape to read, which T-4594 serves from `agent.status`:

- `state.waits`: a list of `{why, stories, actions}`.
- `actions` on a run, for a start that failed.

Each action is as flai serves it, with `host_action` and `enabled`.

- In `$lib/activity.ts`, add both to the types, and a function that gives a story's waiting reason with its actions. It reads `waits` by the story's ID. For an older flai, which sends no `waits`, it falls back to the split of `waiting`, with no actions. Read actions with `actionsOf` from `$lib/actions.ts`.
- In `StoryAgent.svelte`, for a story with no run, draw the reason as now and its actions under it, through `Actions`.
- For a story whose activity is `failed` or `worked` and whose reason waits, draw the reason and its actions under the activity's line. A failed run's own actions go there too.
- Never draw two buttons for one step. While the page shows its own **Retry** or **Start agent**, leave out `agent.restart` and `agent.start` for the story. When that leaves a reason on a failed run with no action, leave out the reason too, since the failure's line says the same.
- Draw the buttons only when the page is `writable`, as Start agent and Retry are.
- When an action has passed, read the agents again.

Links in the words stay as `linked` makes them.

It waits for no task: the shape above is fixed. The story's Go tasks change no file here.

## Done when

- `activity.test.ts` covers a reason found by its story among several, a reason over two stories, one story's ID that begins another's, and the fallback for an older flai.
- `StoryAgent.svelte.test.ts` covers a story with no run whose reason carries **Clear the hold**. It covers a failed start that carries **Start the MCP server** and **Start its agent**, which draws the first beside **Retry** and not the second.
- It covers a reason and a failed run that carry **Restart the agent**, with **Retry** shown and with it hidden, and a page that is not writable.
- A test shows that an action whose host action is off draws the gate, not a button that runs.
- The tests of an older flai's `waiting` pass unchanged.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1072.
