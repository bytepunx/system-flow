---
id: T-4413
type: task
nature: improvement
title: HostActionNotice names a host action that is off and offers Turn on through Actions' gate
status: done
parent: S-1037
owner: alex
created: 2026-12-23T03:56:15Z
updated: 2026-12-24T16:37:38Z
transitions:
  - to: ready
    at: 2026-12-24T16:31:29Z
    by: system-flow
  - to: in-progress
    at: 2026-12-24T16:31:29Z
    by: system-flow
  - to: done
    at: 2026-12-24T16:37:38Z
    by: agent-S-1037
stream: S-1037
tags: [dashboard]
touches: [flaiover/src/lib/components/HostActionNotice.svelte, flaiover/src/lib/components/HostActionNotice.svelte.test.ts, design/components/flaiover/src/lib/components/HostActionNotice.examples.json, flaiover/src/lib/components/Actions.svelte]
usage:
  source: log
  seconds: 369
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 119
      output: 11253
      cache_read: 2336239
      cache_write: 57250
      cost: 1.0613
---
# T-4413 HostActionNotice names a host action that is off and offers Turn on through Actions' gate

## Work

Criterion 1. It waits for nothing in this story; the story waits for S-1032's `Actions.svelte`.

- `HostActionNotice.svelte` takes a host action and, where a page needs it, a sentence on what the action would let the page do. It says which host action is off for the project, then draws the gate `Actions.svelte` draws in an action's place while its host action is off: **Turn on** through `settings.action` while `settings` is on, the shell command for `settings` and **Why** while it is off, and no **Turn on** for a shell-only host action (`SHELL_ONLY`: `settings`, `auto-approve`, `auto-upgrade`, `auto-publish`).
- The gate is not copied. `Actions.svelte` is widened so that the gate is shared, for example by moving the lines under "which is off" into a component both draw, with `Actions.svelte`'s behaviour and test IDs kept as they are.
- Once **Turn on** passes, the notice says the host action is on and tells the page through a callback, so the page can read its state again.
- An examples file for it.

## Done when

- Component tests cover `settings` on, `settings` off, and `auto-approve`, which gets no **Turn on**.
- `Actions.svelte`'s tests still pass unchanged.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Widened by agent-S-1037 to `Actions.svelte`, so the gate stays in one place (criterion 1).
