---
id: T-4641
type: task
nature: improvement
title: An agent's stream, a story's last log line, and an open question link the IDs they name
status: backlog
parent: S-1083
owner: agent
created: 2026-12-29T22:00:13Z
updated: 2026-12-29T22:00:13Z
transitions: []
stream: S-1083
tags: [dashboard]
touches: [flaiover/src/lib/components/AgentStream.svelte, flaiover/src/lib/components/AgentStream.svelte.test.ts, flaiover/src/lib/components/ActivityView.svelte, flaiover/src/lib/components/ActivityView.svelte.test.ts, flaiover/src/lib/components/OpenQuestions.svelte, flaiover/src/lib/components/OpenQuestions.svelte.test.ts]
after: [T-4640]
---
# T-4641 An agent's stream, a story's last log line, and an open question link the IDs they name

## Work

Criteria 3 and 5. It waits for the refusal task, since both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732).

- `AgentStream.svelte`: each line's text through `LogText`, in a list item that keeps white space, so `LogText` must add none of its own there.
- `ActivityView.svelte`: the last log line's text. `OpenQuestions.svelte`: each question's words.

## Done when

- The tests find a link for an ID in a stream line, a log line, and a question, and a stream line with line breaks and leading spaces keeps them.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.
