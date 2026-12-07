---
id: T-3736
type: task
nature: feature
title: Extend the Issues page's summary table with a Create Story column of checkboxes
status: done
parent: S-0881
owner: alex
created: 2026-12-07T23:37:16Z
updated: 2026-12-07T23:50:11Z
transitions:
  - to: ready
    at: 2026-12-07T23:37:36Z
    by: agent-S-0881
  - to: in-progress
    at: 2026-12-07T23:37:36Z
    by: agent-S-0881
  - to: done
    at: 2026-12-07T23:50:11Z
    by: agent-S-0881
stream: S-0881
tags: []
touches: [flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/IssueStories.svelte.test.ts, flaiover/src/lib/issues.ts, flaiover/src/lib/issues.test.ts, "flaiover/src/routes/docs/[...path]/+page.svelte", flaiover/src/routes/docs/docs.svelte.test.ts]
usage:
  source: log
  seconds: 755
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 47
      output: 16635
      cache_read: 2718423
      cache_write: 104905
      cost: 1.6148
---
# T-3736 Extend the Issues page's summary table with a Create Story column of checkboxes

## Work

S-0879 put a separate boxed list of open issues above `design/issues/summary.md` on the docs page, which reads as a replacement of the summary table. Remove that list and instead extend the rendered summary table: a `Create Story` column whose cell is a checkbox for each open issue no open story links, the linking story's ID for an issue an open story links, and empty otherwise. Keep Select all / Select none, Create Story for Selected Issues, and the per-issue results, as a compact bar beside the table, not a separate list. The table keeps the markdown renderer's presentation (prose font size, every column). No `after`: first layer.

## Done when

- The Issues page shows the summary table with every column it had, plus `Create Story`, with checkboxes only on the rows of open issues no open story links.
- Select all / none, Create Story for Selected Issues, and its results work as before, through `POST /api/issues/:id/story`.
- The separate list is gone; vitest covers the column, the toggle, and the create.

## Notes
