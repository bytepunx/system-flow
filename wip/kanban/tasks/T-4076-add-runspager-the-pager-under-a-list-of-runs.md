---
id: T-4076
type: task
nature: remediation
title: Add RunsPager, the pager under a list of runs
status: backlog
parent: S-0966
owner: alex
created: 2026-12-14T20:34:09Z
updated: 2026-12-14T20:34:09Z
transitions: []
stream: S-0966
tags: [dashboard]
touches: [flaiover/src/lib/components/RunsPager.svelte, flaiover/src/lib/components/RunsPager.svelte.test.ts, design/components/flaiover/src/lib/components/RunsPager.examples.json]
after: [T-4075]
---
# T-4076 Add RunsPager, the pager under a list of runs

## Work

Add `flaiover/src/lib/components/RunsPager.svelte`, the pager the assistant's runs panel has inline today, made one component for every list of runs. Its props: a test ID prefix, the page shown (`ActivityPage`: page, size, total), and `onpage`, which asks the caller for another page or size and fetches nothing. It shows `runsCount` ("Runs 21–40 of 57", or "No runs"), **Previous** and **Next** while there is more than one page, each disabled at its end, and **Runs a page**, a select of `RUNS_PAGE_SIZES` whose change keeps the size with `keepRunsPageSize` and asks for page 1 at it. Its test IDs are `<prefix>-pager`, `-count`, `-prev`, `-next`, and `-size`, so that the assistant can keep its `assistant-activity-*` IDs. Test it in `flaiover/src/lib/components/RunsPager.svelte.test.ts`, and write its examples, one page and several pages, in `design/components/flaiover/src/lib/components/RunsPager.examples.json`.

It waits for T-4075, whose sizes and kept size it reads.

## Done when

- The pager shows the count, steps to the previous and next page, and offers 10, 25, 50, and 100 a page.
- Picking a size keeps it for the session and asks for page 1 at that size.
- Previous and Next show only with more than one page, each disabled at its end.
- `flai check` reports no `components.examples` finding for it, and `flai test` passes on the changed paths.

## Notes
