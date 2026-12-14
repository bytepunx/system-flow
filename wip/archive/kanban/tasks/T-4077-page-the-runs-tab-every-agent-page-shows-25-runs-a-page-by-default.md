---
id: T-4077
type: task
nature: remediation
title: Page the Runs tab every agent page shows, 25 runs a page by default
status: done
parent: S-0966
owner: alex
created: 2026-12-14T20:34:17Z
updated: 2026-12-14T22:53:57Z
transitions:
  - to: ready
    at: 2026-12-14T22:51:45Z
    by: agent-S-0966
  - to: in-progress
    at: 2026-12-14T22:51:45Z
    by: agent-S-0966
  - to: done
    at: 2026-12-14T22:53:57Z
    by: agent-S-0966
stream: S-0966
tags: [dashboard]
touches: [flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/AgentPage.svelte.test.ts]
after: [T-4076]
usage:
  source: log
  seconds: 132
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 21
      output: 5862
      cache_read: 1300801
      cache_write: 52391
      cost: 0.7357
---
# T-4077 Page the Runs tab every agent page shows, 25 runs a page by default

## Work

In `flaiover/src/lib/components/AgentPage.svelte`, the `runsTable` snippet lists `past` whole. It is the Runs tab of every agent page that has one: Orchestration, Planning, Analysis, and each defined role's through `RolePage.svelte`, and the story agent's through `StoryAgentsPage.svelte`. Page it in the browser, since every run the page has is at hand. Keep the page asked in the component's state, starting at page 1 and the size `keptRunsPageSize` answers, list only that page of `past`, newest first as now, and put `RunsPager` under the table with the prefix `<kind>-runs`. A smaller list after a reload shows its last page rather than an empty one. The empty case keeps its `<kind>-runs-none` line. The props stay as they are, so `AgentPage.examples.json` and the pages that render it need no change. Test it in `flaiover/src/lib/components/AgentPage.svelte.test.ts` with more than 25 runs: 25 rows on page 1, the rest on page 2, and another size kept for the session.

It waits for T-4076, whose pager it renders.

## Done when

- A page with more than 25 past runs lists 25, newest first, with the pager under them, and Next shows the rest.
- Picking another size lists that many and is kept when another agent page opens in the session.
- A page with 25 runs or fewer lists them all and shows no Previous or Next.
- `flai test` passes on the changed paths.

## Notes
