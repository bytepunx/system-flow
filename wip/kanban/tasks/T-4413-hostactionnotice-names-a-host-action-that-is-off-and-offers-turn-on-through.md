---
id: T-4413
type: task
nature: improvement
title: HostActionNotice names a host action that is off and offers Turn on through Actions' gate
status: backlog
parent: S-1037
owner: alex
created: 2026-12-23T03:56:15Z
updated: 2026-12-23T03:56:15Z
transitions: []
stream: S-1037
tags: [dashboard]
touches: [flaiover/src/lib/components/HostActionNotice.svelte, flaiover/src/lib/components/HostActionNotice.svelte.test.ts, design/components/flaiover/src/lib/components/HostActionNotice.examples.json]
---
# T-4413 HostActionNotice names a host action that is off and offers Turn on through Actions' gate

## Work

Criterion 1. It waits for nothing in this story; the story waits for S-1032's `Actions.svelte`.

- The component takes a host action (and, where a page needs it, a sentence on what the action would let the page do). It draws `Actions.svelte` with a `settings.action` action for it, so that the gate, **Turn on**, and the shell-only rule stay in one place.
- An examples file for it.

## Done when

- Component tests cover `settings` on, `settings` off, and `auto-approve`, which gets no **Turn on**.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
