---
id: S-0966
type: story
nature: remediation
title: Agents Run panes are not paged
status: done
owner: alex
created: 2026-12-14T20:31:52Z
updated: 2026-12-14T23:01:47Z
transitions:
  - to: ready
    at: 2026-12-14T20:31:53Z
    by: alex
  - to: in-progress
    at: 2026-12-14T22:46:08Z
    by: agent-S-0966
  - to: review
    at: 2026-12-14T23:00:14Z
    by: agent-S-0966
  - to: done
    at: 2026-12-14T23:01:47Z
    by: orchestrator
tags: [dashboard, cli]
topics: [dashboard]
touches: [flaiover/src, flaiover/src/lib/strategic.ts, flaiover/src/lib/strategic.test.ts, flaiover/src/lib/components/RunsPager.svelte, flaiover/src/lib/components/RunsPager.svelte.test.ts, design/components/flaiover/src/lib/components/RunsPager.examples.json, flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/AgentPage.svelte.test.ts, flaiover/src/routes/workflow/assistant/+page.svelte, flaiover/src/routes/workflow/assistant/page.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 854
  priced_by: harness
  turns:
    - day: 2026-12-14
      ceremony: 5
      work: 35
  subagents:
    - type: explorer
      runs: 1
      calls: 8
      cost: 0.0158
      last: 2026-12-14T22:55:05Z
    - type: general-purpose
      runs: 4
      calls: 40
      cost: 0.9812
      last: 2026-12-14T22:52:07Z
  models:
    - model: claude-haiku-5-5
      input: 18
      output: 7906
      cache_read: 363583
      cache_write: 65370
      cost: 0.0158
    - model: claude-opus-5-5
      input: 186
      output: 51057
      cache_read: 11329843
      cache_write: 456316
      cost: 6.4076
  strategic:
    - kind: planner
      seconds: 189
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 86
          output: 352
          cache_read: 4063496
          cache_write: 132784
          cost: 0.2866
        - model: claude-opus-5-5
          input: 216
          output: 21214
          cache_read: 16386629
          cache_write: 487933
          cost: 5.5877
    - kind: orchestrator
      seconds: 123
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 27
          output: 327
          cache_read: 935239
          cache_write: 118182
          cost: 0.3733
        - model: claude-sonnet-5-5
          input: 6
          output: 45
          cache_read: 43708
          cache_write: 37602
          cost: 0.0688
cost_of_delay:
  inputs:
    penalty_per_week: 0
    by: alex
    at: 2026-12-14T20:31:52Z
  value: 0
  by: planner-S-0966
  at: 2026-12-14T20:34:56Z
forecast:
  duration: 45m
  delivery: 2026-12-14T23:44:00Z
  basis: "Its own forecast of 45m; 1st in the pull order with an in-progress limit of 2, behind S-0961 and S-0965."
  by: flai
  at: 2026-12-14T22:22:29Z
---
# S-0966 Agents Run panes are not paged

## Goal

All Agent pages have a `Runs` pane that does not have paging implemented causing uncontrolled vertical scrolling.

## Acceptance criteria
- [x] All Agent's `Runs` panes have paging with a default page size of 25.

## Tasks
- T-4075 Add the runs page size, 25 by default, kept for the session apart from the activity log's
- T-4076 Add RunsPager, the pager under a list of runs
- T-4077 Page the Runs tab every agent page shows, 25 runs a page by default
- T-4078 Show the assistant's runs 25 a page with RunsPager
- T-4080 Describe the paged Runs tab and the runs page size in the design and user docs

## Notes

### Planning

Touches, and where each came from:

- `flaiover/src` and `flai/cmd`: declared by the operator, kept. Both are folders. `flaiover/src` stays because the story may add a file there that no task names yet; the tasks name the files below it that they change, and those replace it in the story's claim (ADR-0096). `flai/cmd` stays only because the operator declared it: no task changes it, since the dashboard already holds every run flai serve reports and pages them in the browser. The plan's thread proposes dropping it.
- `flaiover/src/lib/components/AgentPage.svelte` and its test: layout. Its `runsTable` snippet is the one Runs pane every agent page renders: Orchestration, Planning, Analysis, and each defined role through `RolePage.svelte`, and the story agent's page through `StoryAgentsPage.svelte`. It lists `past` whole, unpaged.
- `flaiover/src/routes/workflow/assistant/+page.svelte` and its test: layout. The assistant has no Runs tab; its Activity tab lists its runs, already paged in the browser with `pageRuns`, but at the activity log's default of 20.
- `flaiover/src/lib/strategic.ts` and its test: layout. It holds `pageRuns`, `runsCount`, `ACTIVITY_PAGE_SIZES`, and the session-kept page size that the runs page size joins.
- `flaiover/src/lib/components/RunsPager.svelte`, its test, and `design/components/flaiover/src/lib/components/RunsPager.examples.json`: design. One pager for both runs lists, in place of a second copy of the assistant's inline pager; a new component gets an examples file (`design/components/README.md`).
- `design/system/flaiover-dashboard.md` (sections The layout (S-0947) and The assistant's page (S-0956)) and `docs/users/flaiover.md` (sections A role's page and The assistant's page): co-change and design. `flai touches suggest` ranks them among the files most often changed with `flaiover/src`, and both describe the Runs tab and the assistant's twenty runs a page.

`flai touches suggest` listed CLI and host API files too (`flai/internal/hostapi`, `flai/internal/mcpserver`, `flai/internal/serve`); they co-change with `flai/cmd`, not with paging a list in the browser, so none is predicted.

Figures:

- Forecast 45m, delivery 2026-12-14T21:58:00Z. `flai forecast` gave 32m: the median of 135 s per unit of size over 114 done remediation stories on claude-opus-5-5 in the large band, times size 14 (1 criterion, 13 touches). Raised to 45m because the plan is five tasks, each closed with the flaiover test tier, and a new component with examples; the two folder touches inflate the size with no work of their own, which offsets part of it. Delivery is flai's 21:45, third in the pull order behind S-0963, S-0964, S-0960, and S-0965, moved by the 13 minutes added.
- Cost of delay 0.00 USD a week, as `flai cod` gives it from the operator's only input, a penalty of 0 a week; no revenue or time lost was given, and none is assumed.

No `after`: the story reads no output of another open story.

### Accepted by the orchestrator

- Verified: 61a9cc2d2bfe1a0b25f45c3c9067f9f7d5117641
- At: 2026-12-14T23:01:47Z

Verdict: S-0966 meets its single acceptance criterion at 61a9cc2 and breaks no convention; its close-out passed every step at that commit.
- 1: flaiover/src/lib/strategic.ts, flaiover/src/lib/components/RunsPager.svelte, flaiover/src/lib/components/AgentPage.svelte, flaiover/src/routes/workflow/assistant/+page.svelte, flaiover/src/lib/strategic.test.ts, flaiover/src/lib/components/RunsPager.svelte.test.ts, flaiover/src/lib/components/AgentPage.svelte.test.ts, flaiover/src/routes/workflow/assistant/page.svelte.test.ts
