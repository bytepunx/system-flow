---
id: T-4044
type: task
nature: feature
title: "Write the PromptEditor: the baseline read-only and the project's text below the marker editable, saved alone through flai"
status: done
parent: S-0956
owner: alex
created: 2026-12-11T19:16:58Z
updated: 2026-12-13T01:39:14Z
transitions:
  - to: ready
    at: 2026-12-13T01:23:53Z
    by: agent-S-0956
  - to: in-progress
    at: 2026-12-13T01:31:11Z
    by: agent-S-0956
  - to: done
    at: 2026-12-13T01:39:14Z
    by: agent-S-0956
stream: S-0956
tags: [dashboard]
touches: [flaiover/src/lib/components/PromptEditor.svelte, flaiover/src/lib/components/PromptEditor.svelte.test.ts, flaiover/src/routes/api/assistant/prompt/+server.ts, flaiover/src/routes/api/assistant/prompt/prompt.test.ts, design/components/flaiover/src/lib/components/PromptEditor.examples.json]
usage:
  source: log
  seconds: 483
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 100
      output: 30223
      cache_read: 6649196
      cache_write: 162186
      cost: 2.9371
---
# T-4044 Write the PromptEditor: the baseline read-only and the project's text below the marker editable, saved alone through flai

## Work

Write `PromptEditor.svelte`: the role file's text above the marker read-only and an editor for the text below it, linted as the operator types with flai's markdown subset through `/api/docs/lint` as the document editor does (ADR-0145). Save sends only the text below the marker.

Write the route `/api/assistant/prompt` (renamed from the planner's `/api/assistant/settings`, which reads as the Settings tab's and sits beside S-0955's `/api/assistant/[id]`):

- GET reads `design/workflows/roles/assistant.md` with `doc.show` and answers its path, the baseline (the body above the marker), the project's text (below it), the hash, and whether the `settings` host action is on, with the command that turns it on.
- PUT `{ additions, hash }` refuses with 403 and the command while the `settings` host action is off, reads the file again, rebuilds it with the baseline as read and the new text under the marker, lints the whole with `doc.lint` and refuses with the findings, then saves with `doc.save` and the hash, so a change made meanwhile is a 409. A file with no marker, or none at all, is refused, naming it.

No host method gates `doc.save` on the `settings` action, so the route checks it, from `settings.get`, as the Settings tab's writes are gated. Add the component's examples. Layer 1, beside T-4062.

## Done when

Tests cover the split at the marker, a save that changes only the project's text, the gate while `settings` is off, a stale hash refused, and a lint refusal; the examples check passes; and the flaiover tiers pass under `flai test` on the files.

## Notes
