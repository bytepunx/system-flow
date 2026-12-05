---
id: T-3711
type: task
nature: feature
title: A form's pending edits are kept per browser and laid over a fresh read when the form opens again
status: done
parent: S-0871
owner: alex
created: 2026-12-05T19:50:26Z
updated: 2026-12-05T19:53:45Z
transitions:
  - to: ready
    at: 2026-12-05T19:50:39Z
    by: agent-S-0871
  - to: in-progress
    at: 2026-12-05T19:50:39Z
    by: agent-S-0871
  - to: done
    at: 2026-12-05T19:53:45Z
    by: agent-S-0871
stream: S-0871
tags: []
touches: [flaiover/src/lib/formdraft.ts, flaiover/src/lib/formdraft.test.ts]
usage:
  source: log
  seconds: 186
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 18
      output: 7402
      cache_read: 1254132
      cache_write: 34628
      cost: 0.6227
---
# T-3711 A form's pending edits are kept per browser and laid over a fresh read when the form opens again

## Work

Add `flaiover/src/lib/formdraft.ts`, a small module that keeps a form's pending edits in the browser's `localStorage`, so that they outlive a remount of the form and a reload of the page. A draft is stored under one key per project and form, such as `flaiover-draft:<project>:item:S-0871`, as `{ hash, seed, current }`: the hash of the read the form was filled from, the fields as filled (seed), and the fields as the user has them now (current). It offers:

- `keepDraft(key, hash, seed, current)`: stores the draft, or removes it when `current` equals `seed`, so a form with nothing changed leaves nothing behind.
- `restoreDraft(key, fresh)`: the stored draft laid over the fields `fresh` of a new read with `rebase(seed, current, fresh)` from `$lib/form`, with the stored hash and whether any field the user changed was changed by the new read too (a conflict); `null` when there is no draft or it does not parse.
- `hasDraft(key)` and `dropDraft(key)`.
- The key names the current project from `projectState.current` so two projects' items never share a draft.

Storage that is blocked, as in a private window, is no failure: every call is a no-op and restore answers `null`.

It waits on no task. The editor's task waits on this one, because it imports it.

## Done when

- `flaiover/src/lib/formdraft.test.ts` covers keep, restore over a fresh read (an untouched field takes the new value, a changed one keeps the user's), the conflict flag, removal when current equals seed, drop, a malformed entry, and blocked storage.
- `flai test flaiover/src/lib/formdraft.ts flaiover/src/lib/formdraft.test.ts` passes.

## Notes
