---
id: T-4644
type: task
nature: improvement
title: The editors link the IDs in flai's refusals and check findings
status: backlog
parent: S-1084
owner: agent
created: 2026-12-29T22:00:21Z
updated: 2026-12-29T22:00:21Z
transitions: []
stream: S-1084
tags: [dashboard]
touches: [flaiover/src/lib/components/PromptEditor.svelte, flaiover/src/lib/components/PromptEditor.svelte.test.ts, flaiover/src/lib/components/DocEditor.svelte, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/components/ItemEditor.svelte, flaiover/src/lib/components/ItemEditor.svelte.test.ts, flaiover/src/lib/components/NewAdrForm.svelte, flaiover/src/lib/components/NewAdrForm.svelte.test.ts, flaiover/src/lib/components/explorer/ExampleList.svelte, flaiover/src/lib/components/explorer/ExampleList.svelte.test.ts]
after: [T-4643]
---
# T-4644 The editors link the IDs in flai's refusals and check findings

## Work

Criteria 2, 3, and 4. It waits for the panels' task, since both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732).

- Draw each editor's refusal, a document's read-only reason, and each finding's message with `LogText`. The path, line, level, and rule beside a message stay as they are.
- A lint finding drawn as a button that leads to its line, in `DocEditor` and `PromptEditor`, keeps its text.

## Done when

- Each test finds a link for an ID in a refused save's finding, and a refusal with no findings still draws. The lint buttons hold no link.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.
