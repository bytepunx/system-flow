---
id: T-4408
type: task
nature: improvement
title: lib/refusal.ts reads a refusal's actions, and Refusal.svelte draws its message and buttons, with an older flai's enable as a fallback
status: done
parent: S-1036
owner: alex
created: 2026-12-23T03:55:20Z
updated: 2026-12-24T22:45:16Z
transitions:
  - to: ready
    at: 2026-12-24T22:36:59Z
    by: agent-S-1036
  - to: in-progress
    at: 2026-12-24T22:37:01Z
    by: agent-S-1036
  - to: done
    at: 2026-12-24T22:45:16Z
    by: agent-S-1036
stream: S-1036
tags: [dashboard]
touches: [flaiover/src/lib/refusal.ts, flaiover/src/lib/refusal.test.ts, flaiover/src/lib/components/Refusal.svelte, flaiover/src/lib/components/Refusal.svelte.test.ts, design/components/flaiover/src/lib/components/Refusal.examples.json]
usage:
  source: log
  seconds: 495
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 168
      output: 18370
      cache_read: 3516851
      cache_write: 85248
      cost: 1.5979
---
# T-4408 lib/refusal.ts reads a refusal's actions, and Refusal.svelte draws its message and buttons, with an older flai's enable as a fallback

## Work

Criterion 1. It waits for nothing in this story; the story waits for S-1032's `Actions.svelte` and S-1035's refusal data.

- `lib/refusal.ts`: from a failed response's JSON (`{...data, error}`, as `respond()` in `lib/server/respond.ts` returns it), read the message and the actions. With only `enable` (a flai older than S-1035), build a description of the host action that is off and an **Upgrade flai** action.
- `Refusal.svelte`: the message, then `Actions.svelte` with the actions.
- An examples file for `Refusal.svelte`.

## Done when

- Tests cover a refusal with actions, one with only `enable`, and one with neither.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
