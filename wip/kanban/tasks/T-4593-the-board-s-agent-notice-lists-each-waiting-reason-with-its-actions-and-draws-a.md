---
id: T-4593
type: task
nature: remediation
title: The board's agent notice lists each waiting reason with its actions, and draws a failed start's under its words
status: backlog
parent: S-1072
owner: alex
created: 2026-12-28T23:44:20Z
updated: 2026-12-28T23:44:20Z
transitions: []
stream: S-1072
tags: [dashboard]
touches: [flaiover/src/lib/components/HostAgentNotice.svelte, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts]
after: [T-4591]
---
# T-4593 The board's agent notice lists each waiting reason with its actions, and draws a failed start's under its words

## Work

`HostAgentNotice.svelte` on the board shows the whole `waiting` string. It is the only place `tried`'s reason shows today, and it has no button for it.

- With `waits` from flai, list each reason on its own line, linked as now, with its actions under it through `Actions`. Do so in both places the notice shows why a ready story waits.
- For a failed start, `state.last` with an error, draw the run's actions under its words. The link to the Harnesses page stays.
- For an older flai, which sends no `waits`, show the joined string as now.
- The collapse compares what the notice says, so a reason that comes or goes still opens it again. Keep that by the words. An action's `enabled` that changes does not open it.

Use the types and the function T-4591 adds to `$lib/activity.ts`.

It waits for T-4591, whose types it reads. Both change flaiover, whose test tiers run over the whole project.

## Done when

- `HostAgentNotice.svelte.test.ts` covers two reasons with one button under the right one, a failed start with **Restart the agent**, a click that posts `agent.restart` with the story, and the joined string of an older flai.
- A test shows that a collapsed notice stays collapsed when only an action's `enabled` changes, and opens when a reason changes.
- The tests there today pass unchanged.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1072.
