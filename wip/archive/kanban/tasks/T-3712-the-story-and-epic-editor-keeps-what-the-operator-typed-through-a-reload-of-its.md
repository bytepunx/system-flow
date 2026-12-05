---
id: T-3712
type: task
nature: feature
title: The story and epic editor keeps what the operator typed through a reload of its data or of the page
status: done
parent: S-0871
owner: alex
created: 2026-12-05T19:50:35Z
updated: 2026-12-05T20:04:56Z
transitions:
  - to: ready
    at: 2026-12-05T19:54:40Z
    by: agent-S-0871
  - to: in-progress
    at: 2026-12-05T19:54:40Z
    by: agent-S-0871
  - to: done
    at: 2026-12-05T20:04:56Z
    by: agent-S-0871
stream: S-0871
tags: []
touches: [flaiover/src/lib/components/ItemEditor.svelte, flaiover/src/lib/components/ItemEditor.svelte.test.ts, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-3711]
usage:
  source: log
  seconds: 616
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 36
      output: 14811
      cache_read: 2509493
      cache_write: 69291
      cost: 1.246
---
# T-3712 The story and epic editor keeps what the operator typed through a reload of its data or of the page

## Work

`ItemEditor.svelte` fills every field from `/api/items/<id>/edit` each time it mounts or loads, so a remount of the form, a load, or a reload of the page throws away what the operator typed. Make it keep the pending edits with `$lib/formdraft` (T-3711), keyed `item:<id>`:

- After each change of a field, keep the draft (the hash and fields it was filled from, and the fields now); with nothing changed, none is kept.
- On load, lay a kept draft over the fresh read: untouched fields take the new values, changed ones keep the operator's. The save carries the fresh hash, unless a field the operator changed was changed by the fresh read too: then it carries the draft's hash, so the save meets the existing conflict choice rather than writing over the other change unseen.
- Drop the draft on a successful save, on Cancel, and on "Load the current version (discards your edits)".
- On the item page (`routes/items/[id]/+page.svelte`), open the editor on its own when the item can be edited and a draft of it is kept, so a page reloaded mid-edit shows the form with the edits.

Then say so in `design/system/flaiover-dashboard.md` § Forms read again (S-0574) and in `docs/users/flaiover.md` § Editing a story or an epic.

It waits for T-3711, whose module it imports.

## Done when

- A component test shows: an edit kept across a remount of the editor; an untouched field taking the fresh value; a both-changed field sending the draft's hash; the draft dropped on save and on Cancel.
- An item page test shows the editor opening on its own over a kept draft.
- `flai test` on the changed paths passes.

## Notes
