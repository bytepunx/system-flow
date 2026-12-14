---
id: T-4078
type: task
nature: remediation
title: Show the assistant's runs 25 a page with RunsPager
status: backlog
parent: S-0966
owner: alex
created: 2026-12-14T20:34:21Z
updated: 2026-12-14T20:34:21Z
transitions: []
stream: S-0966
tags: [dashboard]
touches: [flaiover/src/routes/workflow/assistant/+page.svelte, flaiover/src/routes/workflow/assistant/page.svelte.test.ts]
after: [T-4076]
---
# T-4078 Show the assistant's runs 25 a page with RunsPager

## Work

The assistant's page has no Runs tab: its Activity tab, `runsPanel` in `flaiover/src/routes/workflow/assistant/+page.svelte`, lists its runs, already paged in the browser with `pageRuns`, but at the activity log's kept size, 20 by default, with its own inline pager. Start it at `keptRunsPageSize` instead, and replace the inline pager with `RunsPager` under the prefix `assistant-activity`, so that its test IDs stay as they are. Update `flaiover/src/routes/workflow/assistant/page.svelte.test.ts` for 25 a page and the runs' sizes.

It waits for T-4076, whose pager it renders. It touches no file T-4077 touches, so the two run together.

## Done when

- The assistant's Activity tab lists 25 runs a page by default and offers 10, 25, 50, and 100.
- The size picked is kept with the runs' size, shared with the agent pages' Runs tabs, not the activity log's.
- Its `assistant-activity-*` test IDs are unchanged.
- `flai test` passes on the changed paths.

## Notes
