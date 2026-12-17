---
id: T-4158
type: task
nature: improvement
title: Record another occurrence of an issue, or close it, from the issue's own page
status: done
parent: S-0982
owner: alex
created: 2026-12-17T08:31:06Z
updated: 2026-12-17T14:52:43Z
transitions:
  - to: ready
    at: 2026-12-17T14:46:43Z
    by: agent-S-0982
  - to: in-progress
    at: 2026-12-17T14:46:43Z
    by: agent-S-0982
  - to: done
    at: 2026-12-17T14:52:43Z
    by: agent-S-0982
stream: S-0982
tags: [dashboard]
touches: [flaiover/src/lib/components/IssueActions.svelte, flaiover/src/lib/components/IssueActions.svelte.test.ts, design/components/flaiover/src/lib/components/IssueActions.examples.json, "flaiover/src/routes/docs/[...path]/+page.svelte", flaiover/src/routes/docs/docs.svelte.test.ts]
after: [T-4155, T-4156]
usage:
  source: log
  seconds: 360
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 35
      output: 9721
      cache_read: 2357823
      cache_write: 72667
      cost: 1.1433
---
# T-4158 Record another occurrence of an issue, or close it, from the issue's own page

## Work

Add `flaiover/src/lib/components/IssueActions.svelte`. In `flaiover/src/routes/docs/[...path]/+page.svelte`, draw it on an issue's own document, `design/issues/I-nnnn-<slug>.md`, below the front matter panel. It offers two actions on an open issue:

- **Record another occurrence**, with an optional story, cost, and note. It posts to `POST /api/issues/:id/bump`.
- **Close**, with a reason, which is required. It posts to `POST /api/issues/:id/close`.

On a closed issue, it offers neither action and says the issue is closed. Once flai answers, it names the new count, or says the issue is closed, with the commit or `commit_error`. The page then draws the document again. On a refusal, it shows flai's words and keeps what was typed. Read-only, it says so and posts nothing.

Write its examples in `design/components/flaiover/src/lib/components/IssueActions.examples.json`.

It waits for T-4155, whose routes it calls. It also waits for T-4156, because both change `flaiover/src/routes/docs/[...path]/+page.svelte` and `flaiover/src/routes/docs/docs.svelte.test.ts`.

## Done when

- `flaiover/src/lib/components/IssueActions.svelte.test.ts` checks each action's request and answer, a close refused without a reason, a closed issue offered neither action, a refusal of flai's shown with the fields kept, and the read-only state.
- `flaiover/src/routes/docs/docs.svelte.test.ts` shows the actions on an issue's document, and not on `design/issues/summary.md` or any other document.
- `flai test` passes on the changed paths, `components.examples` included.

## Notes
