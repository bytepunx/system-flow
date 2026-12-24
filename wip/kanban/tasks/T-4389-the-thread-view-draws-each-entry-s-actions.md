---
id: T-4389
type: task
nature: feature
title: The thread view draws each entry's actions
status: backlog
parent: S-1032
owner: alex
created: 2026-12-23T03:51:54Z
updated: 2026-12-23T03:51:54Z
transitions: []
stream: S-1032
tags: [dashboard]
touches: [flaiover/src/lib/server/repo.ts, flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, design/components/flaiover/src/lib/components/Threads.examples.json]
after: [T-4388]
---
# T-4389 The thread view draws each entry's actions

## Work

Criterion 5, threads. It waits for T-4388, whose `Actions.svelte` it uses.

- Add the actions to `ThreadEntry` in `lib/server/repo.ts` (about line 61), and to the local `Entry` type in `Threads.svelte` (about lines 16–35), or import the server's type.
- Draw each entry's actions under its text with `Actions.svelte` (entries list about lines 320–355).
- Add an example with an entry carrying **Rebase and resolve** to `Threads.examples.json`.

## Done when

- A test in `Threads.svelte.test.ts` mounts a thread whose entry has an action and finds its button, and none on an entry without actions.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
