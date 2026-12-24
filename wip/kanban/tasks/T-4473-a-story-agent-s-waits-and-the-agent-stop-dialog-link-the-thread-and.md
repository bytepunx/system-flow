---
id: T-4473
type: task
nature: improvement
title: A story agent's waits and the agent stop dialog link the thread and conversations they name
status: backlog
parent: S-1053
owner: alex
created: 2026-12-23T05:56:18Z
updated: 2026-12-23T05:56:18Z
transitions: []
stream: S-1053
tags: [dashboard]
touches: [flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/AgentStopConfirm.svelte, flaiover/src/lib/components/AgentStopConfirm.svelte.test.ts]
---
# T-4473 A story agent's waits and the agent stop dialog link the thread and conversations they name

## Work

Criteria 3 and 7. It waits for nothing in this story; the story waits for S-1048's `IdLink`.

- `StoryAgent.svelte`: "It asked in TH-nnnn" links the thread, and each conversation the agent waits in links to `/messages#<id>`, one `IdLink` per conversation in place of the joined list.
- `AgentStopConfirm.svelte`: the thread the agent waits on links; the item it acts on stays text, as table F says. A new test file.

## Done when

- The tests find the thread link and each conversation link.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. S-1049 changes `StoryAgent.svelte`'s reasons; this task changes its waiting lines.
