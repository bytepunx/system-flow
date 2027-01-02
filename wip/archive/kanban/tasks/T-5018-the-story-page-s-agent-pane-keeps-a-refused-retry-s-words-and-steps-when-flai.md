---
id: T-5018
type: task
nature: remediation
title: The story page's Agent pane keeps a refused Retry's words and steps when flai no longer shows the agent, the guide says so, and I-0582 is closed
status: done
parent: S-1159
owner: alex
created: 2027-01-02T11:22:21Z
updated: 2027-01-02T12:43:24Z
transitions:
  - to: ready
    at: 2027-01-02T12:39:37Z
    by: agent-S-1159
  - to: in-progress
    at: 2027-01-02T12:39:37Z
    by: agent-S-1159
  - to: done
    at: 2027-01-02T12:43:24Z
    by: agent-S-1159
stream: S-1159
tags: [flaiover]
touches: [flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0582-a-refused-retry-on-a-story-s-page-shows-nothing-when-the-agent-host-action-was.md, design/issues/summary.md]
usage:
  source: log
  seconds: 227
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 12
      output: 2155
      cache_read: 1686221
      cache_write: 38450
      cost: 0.688
    - model: claude-sonnet-5-6
      input: 14
      output: 8229
      cache_read: 267402
      cache_write: 82326
      cost: 0.3149
---
# T-5018 The story page's Agent pane keeps a refused Retry's words and steps when flai no longer shows the agent, the guide says so, and I-0582 is closed

## Work

`StoryAgent.svelte` asks for the agents again after each Retry. When the `agent` host action was turned off after the page loaded, the answer has `enabled: false`, `storyActivity` leaves the failed agent out, and the section for a story with no activity is drawn only for `canStart` or a refused `start`. So the refusal of a `restart` goes with the section.

1. Draw the section without an activity for any refusal of this story's, a `restart`'s too, with its words and, under them, `Refusal` with its steps. Keep `story-agent-retry-error` as the test ID of a refused restart.
2. Fix that section's line for a refused restart. It says "flai serve has started no agent for this story", which is untrue of a story whose agent failed. Say that flai serve has started no other agent.
3. Drop the refusal once the action it names is on again. **Turn on agent** passes, the pane asks for the agents, and the failed agent and **Retry** come back in the other section, which would draw the old refusal with a fresh **Turn on agent** under it. When the answer goes from `enabled: false` to `enabled: true`, clear the refusal. Leave a refusal alone while `enabled` does not change, so the outcome of a button such as **Deny the protected paths on opencode** still shows.
4. Say the same in the component's header comment, in `design/system/flaiover-dashboard.md`, the paragraph "A refused start of an agent (S-1071)", and in `docs/users/flaiover.md`, the paragraph "A refused start of an agent". Give each new behaviour a sentence of its own.
5. Close the issue from the worktree: `flai issue close I-0582 --reason`, saying what fixed it.

Leave `storyActivity` in `$lib/activity.ts` as it is: the board's dots read it too. Leave `ActivityView.svelte` as it is: the Activity page hands it every story, whether the action is on or off, so a refused Retry stays there.

## Done when

- A test shows a failed agent with the action on, has flai refuse Retry with "Turn on agent" and answer `enabled: false` from then on, and finds the refusal's words and its **Turn on agent** button. It fails on the code before this task.
- The same test finds neither **Retry** nor the line that no agent was started.
- A test has **Turn on agent** pass and flai answer `enabled: true`, and finds the failed agent, **Retry**, and no refusal.
- Tests cover the failure cases: **Turn on agent** fails, and the refusal stays with the button's reason; the Retry request cannot be made and the action is off, and its message shows with no step; reading the agents again fails, and the pane keeps what it had.
- The refusal is not drawn on the next story's page, with the action off.
- The test that the pane shows nothing while the action is off, with nothing refused, still passes unchanged.
- The design paragraph and the users' guide say that the refusal stays when the action was turned off after the page loaded, and that it goes once the action is on.
- I-0582 is closed with its reason, and `design/issues/summary.md` no longer lists it.

## Notes
