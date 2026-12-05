---
id: T-3714
type: task
nature: remediation
title: The document editor keeps unsaved changes per document through a remount and a reload of the page
status: done
parent: S-0871
owner: alex
created: 2026-12-05T19:51:26Z
updated: 2026-12-05T20:04:48Z
transitions:
  - to: ready
    at: 2026-12-05T19:54:41Z
    by: agent-S-0871
  - to: in-progress
    at: 2026-12-05T19:54:41Z
    by: agent-S-0871
  - to: done
    at: 2026-12-05T20:04:48Z
    by: agent-S-0871
stream: S-0871
tags: [flaiover]
touches: [flaiover/src/lib/components/DocEditor.svelte, flaiover/src/lib/components/DocEditor.svelte.test.ts, flaiover/src/lib/edit.ts, flaiover/src/lib/editor.svelte.ts, flaiover/src/lib/components/EditorDialog.svelte, flaiover/src/lib/components/EditorDialog.svelte.test.ts, "flaiover/src/routes/edit/[...path]/+page.svelte"]
after: [T-3711]
usage:
  source: log
  seconds: 607
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 43
      output: 17623
      cache_read: 2985899
      cache_write: 82445
      cost: 1.4825
---
# T-3714 The document editor keeps unsaved changes per document through a remount and a reload of the page

## Work

`DocEditor.svelte`, behind the editor dialog and `/edit/[...path]`, replaces its body with a fresh read each time it mounts or its `path` or `story` changes, so a remount or a reload of the page loses unsaved changes. Keep them with `$lib/formdraft` (T-3711), one draft per project, story branch, and path, keyed such as `doc:<story>:<path>`:

- After each change, keep the draft with what the body was read as; with the body as read, keep none.
- On load, lay a kept draft over the fresh read: the operator's body wins. When the document changed on disk since the draft was kept, say so above the editor and let the save meet the conflict the editor already reports, rather than writing over the other change unseen.
- Drop the draft on a save flai accepted and on the editor's discard.

It waits for T-3711, whose module it imports.

## Done when

- `DocEditor.svelte.test.ts` shows an edit kept across a remount, the notice when the read changed under a kept draft, and the draft dropped on save and on discard.
- `flai test` on the two paths passes.

## Notes
