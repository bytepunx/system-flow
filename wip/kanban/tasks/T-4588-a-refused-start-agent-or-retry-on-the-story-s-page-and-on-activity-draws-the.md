---
id: T-4588
type: task
nature: remediation
title: A refused Start agent or Retry on the story's page and on Activity draws the refusal's buttons, reason, and Why under its words
status: done
parent: S-1071
owner: alex
created: 2026-12-28T23:39:46Z
updated: 2026-12-29T10:36:38Z
transitions:
  - to: ready
    at: 2026-12-29T10:32:02Z
    by: system-flow
  - to: in-progress
    at: 2026-12-29T10:32:02Z
    by: system-flow
  - to: done
    at: 2026-12-29T10:36:38Z
    by: agent-S-1071
stream: S-1071
tags: [dashboard]
touches: [flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/ActivityView.svelte, flaiover/src/lib/components/ActivityView.svelte.test.ts, flaiover/src/lib/components/WorktreeUncommitted.svelte]
after: [T-4586]
usage:
  source: log
  seconds: 276
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-6
      input: 192
      output: 3239
      cache_read: 664949
      cache_write: 42209
      cost: 0.5362
---
# T-4588 A refused Start agent or Retry on the story's page and on Activity draws the refusal's buttons, reason, and Why under its words

## Work

`Refusal.svelte` is on none of the places the operator starts an agent from, so what flai sends with a refused start is lost there. `act` in `StoryAgent.svelte` and `retry` in `ActivityView.svelte` keep the answer's `error` string alone.

- Read the failed answer with `refusalOf` from `$lib/refusal.ts`, and keep the refusal beside the message.
- Keep drawing the message as now, through `linked` in `StoryAgent.svelte` and `LogText` in `ActivityView.svelte`, since both turn a settings page or a log path in it into a link. Under it draw `Refusal` with an empty message, for any case but `plain`, as `AcceptFindings.svelte` does.
- `StoryAgent.svelte` draws an error in three places: for Retry, for Start agent, and for Start agent on a story with no run. Give all three the same.
- When an action a refusal carries has passed, read the agents again, so that the page shows the start it made.
- A request that could not be made has a message and no refusal.

This also shows the buttons S-1056 puts on these refusals, such as **Turn on agent** and **Start the MCP server**, which these two places drop today.

It waits for T-4586, whose case for a button with a shell step it draws. Both change flaiover, whose test tiers run over the whole project.

## Done when

- `StoryAgent.svelte.test.ts` covers a refused start and a refused Retry that answer a `reason` and a `guide`: the message, the reason, and **Why**. It also covers one that answers an action and a guide, with the button beside them.
- `ActivityView.svelte.test.ts` covers the same for Retry.
- A refusal with neither shows its message alone, and the tests of links in the message pass unchanged.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1071.
