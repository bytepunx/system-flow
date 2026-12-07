---
id: T-3733
type: task
nature: improvement
title: "Issue picker on the Issues page: select issues, select all or none, and create a story for each selected"
status: done
parent: S-0879
owner: alex
created: 2026-12-07T23:10:12Z
updated: 2026-12-07T23:14:47Z
transitions:
  - to: ready
    at: 2026-12-07T23:10:36Z
    by: agent-S-0879
  - to: in-progress
    at: 2026-12-07T23:10:36Z
    by: agent-S-0879
  - to: done
    at: 2026-12-07T23:14:47Z
    by: agent-S-0879
stream: S-0879
tags: [dashboard]
touches: [flaiover/src/lib/issues.ts, flaiover/src/lib/issues.test.ts, flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/IssueStories.svelte.test.ts, design/components/flaiover/src/lib/components/IssueStories.examples.json, "flaiover/src/routes/docs/[...path]/+page.svelte", flaiover/src/routes/docs/docs.svelte.test.ts]
usage:
  source: log
  seconds: 251
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 25
      output: 5851
      cache_read: 1741315
      cache_write: 61803
      cost: 0.9034
---
# T-3733 Issue picker on the Issues page: select issues, select all or none, and create a story for each selected

## Work

On the docs page at `design/issues/summary.md` (the rail's Documentation › Issues), show above the rendered summary a section, `IssueStories.svelte`, in the style of the review page's Issues section (`Review.svelte`, S-0198):

- It reads `GET /api/issues` and lists every open issue no open story links (`status` open, `story` empty), by ID, each with a checkbox, the ID linking its document (`issueDocPath`), its title, and its class. None is checked when the page opens.
- A select all / select none toggle checks or unchecks every row.
- **Create Story for Selected Issues** is enabled only while at least one row is checked and the dashboard is writable (`/api/board`'s `writable`). It posts `POST /api/issues/:id/story` with `{}` for each checked issue, one at a time, then names each story made, linked, and each issue that failed with flai's words, as the review page does, and reads the list again, so an issue now linked by a story drops out.
- With no open unlinked issue it says so; a failed read shows the error.

Pure logic (which issues are offered, the toggle's state and words) goes in `flaiover/src/lib/issues.ts` with tests in `issues.test.ts`. The component has a jsdom test, and an examples file under `design/components/flaiover/src/lib/components/` like its siblings. The docs page mounts it only for `design/issues/summary.md`. `Review.svelte` is left as it is. Build only from the token utilities already used on the review page's Issues section.

Waits for nothing: the first layer, beside T-3734, which touches only documentation.

## Done when

- The Issues page lists open unlinked issues with checkboxes, a select all / none toggle, and a create button disabled with none checked or when read-only.
- Pressing it makes a backlog story per checked issue through `/api/issues/:id/story` and reports each result.
- `flai test` on the changed paths passes.

## Notes
