---
id: T-3713
type: task
nature: remediation
title: The new story and new ADR forms keep what the operator typed through a remount and a reload of the page
status: done
parent: S-0871
owner: alex
created: 2026-12-05T19:51:19Z
updated: 2026-12-05T20:04:46Z
transitions:
  - to: ready
    at: 2026-12-05T19:54:40Z
    by: agent-S-0871
  - to: in-progress
    at: 2026-12-05T19:54:40Z
    by: agent-S-0871
  - to: done
    at: 2026-12-05T20:04:46Z
    by: agent-S-0871
stream: S-0871
tags: [flaiover]
touches: [flaiover/src/lib/components/NewItemForm.svelte, flaiover/src/lib/components/NewItemForm.svelte.test.ts, flaiover/src/lib/components/NewAdrForm.svelte, flaiover/src/lib/components/NewAdrForm.svelte.test.ts]
after: [T-3711]
usage:
  source: log
  seconds: 606
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 27
      output: 11223
      cache_read: 1901613
      cache_write: 52506
      cost: 0.9442
---
# T-3713 The new story and new ADR forms keep what the operator typed through a remount and a reload of the page

## Work

`NewItemForm.svelte` (route `/new`) and `NewAdrForm.svelte` (route `/adrs/new`) hold what the operator types in `$state` only, so a reload of the page or a remount of the form loses it. Keep it with `$lib/formdraft` (T-3711), one draft per project and form, keyed such as `new-item` and `new-adr`:

- After each change of a field, keep the draft; with every field as the form opened it, keep none.
- When the form mounts with a kept draft, fill its fields from the draft. The template that fills an empty or still-template body fills it only when the draft holds no body.
- Drop the draft when flai created the item or the ADR, and when the operator clears or leaves the form through its own cancel, where it has one.

These forms are filled once from a template, not from an item, so they have no hash to rebase against: the draft is laid over the empty form as it is.

It waits for T-3711, whose module it imports.

## Done when

- `NewItemForm.svelte.test.ts` shows a typed title and body kept across a remount, the template not written over a kept body, and the draft dropped after a create.
- `NewAdrForm.svelte.test.ts` shows the same for its fields.
- `flai test` on the four paths passes.

## Notes
