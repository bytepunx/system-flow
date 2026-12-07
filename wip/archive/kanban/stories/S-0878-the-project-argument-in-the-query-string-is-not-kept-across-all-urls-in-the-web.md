---
id: S-0878
type: story
nature: remediation
title: The project argument in the query string is not kept across all URLs in the web client
status: done
owner: alex
created: 2026-12-07T20:01:13Z
updated: 2026-12-07T20:32:45Z
transitions:
  - to: ready
    at: 2026-12-07T20:01:14Z
    by: alex
  - to: in-progress
    at: 2026-12-07T20:01:19Z
    by: agent-S-0878
  - to: review
    at: 2026-12-07T20:31:22Z
    by: agent-S-0878
  - to: done
    at: 2026-12-07T20:32:45Z
    by: orchestrator
tags: [dashboard]
touches: [flaiover/src, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1797
  priced_by: harness
  turns:
    - day: 2026-12-07
      ceremony: 3
      work: 45
  models:
    - model: claude-opus-5-5
      input: 270
      output: 78850
      cache_read: 10317896
      cache_write: 607057
      cost: 7.6277
  strategic:
    - kind: orchestrator
      seconds: 146
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 52
          output: 440
          cache_read: 1533721
          cache_write: 271965
          cost: 0.5942
        - model: claude-sonnet-5-5
          input: 10
          output: 107
          cache_read: 126915
          cache_write: 40272
          cost: 0.1388
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: alex
    at: 2026-12-07T20:01:13Z
  value: 12.5
  by: planner-S-0878
  at: 2026-12-07T20:05:36Z
forecast:
  duration: 2h
  delivery: 2026-12-07T22:00:00Z
  basis: "flai forecast's 8m counts only 2 criteria and 1 touch; the plan has four tasks over about 20 flaiover files, each with new vitest cases, and the flaiover tiers (vitest, svelte-check) in every task's test and in the close-out, so 2h from the 20:02 start."
  by: planner-S-0878
  at: 2026-12-07T20:05:36Z
---
# S-0878 The project argument in the query string is not kept across all URLs in the web client

## Goal

When following a link from the board, the URL does not carry the query parameter specifying the project through to new pages. This results in operators attempting to follow a link for one project getting redirected to content in another project.

The query parameter needs to carry through all URLs/links/API calls so that the operator can consistently work within the project they have open in a browser tab.

## Acceptance criteria
- [x] Links/Actions/API calls always include the project the call is being made for
- [x] The browser client app should include the query parameter setting the project consistently through the app.

## Tasks
- T-3729 Every same-origin link and the address bar carry the tab's project
- T-3730 The design says how the dashboard keeps a tab's project across links
- T-3731 Links the server builds and the login redirect keep the project
- T-3732 Every goto and load redirect names the tab's project

## Notes

### Planning

Touches:

- `flaiover/src`: declared by the operator, and kept. It is a folder touch because the explorer counted about 90 internal URL builds in about 40 files under it, and T-3729's tagger may yet show that one of them needs a change no task names. In the story's claim, the files its tasks name replace it (ADR-0096), and `flai task done` narrows it to the files the branch changes.
- `design/system/flaiover-dashboard.md`: from the design. Its bullet "Choosing a project, client-side" under § One dashboard for every project (S-0080) says that only nav links carry `?project=`. T-3730 rewrites that bullet. `flai touches suggest` also ranks this file first by co-change with `flaiover/src`, at 20%.
- Every file under `flaiover/src` that the tasks name comes from the layout. The explorer read the code and found where each URL is built: `hrefFor` in `lib/server/inbox.ts`, `decide` in `lib/server/auth.ts`, the login redirect in `hooks.server.ts`, the login page, and the `goto` and `redirect` calls in `routes/board`, `routes/new`, `routes/adrs/new`, and `routes/charts`.
- Not predicted: the other co-change files that `flai touches suggest` lists, such as `flai/internal/hostapi/writes.go`, `docs/users/flaiover.md`, and `design/system/flai-cli.md`. No flai command or host method changes. `docs/users/flaiover.md` § More than one project is raised on the plan's thread.

Figures:

- Forecast 2h, adjusted from `flai forecast`'s 8m. The 8m comes from size 3 (2 criteria, 1 touch) at the median of 152 s per unit for small remediation stories. That size does not see the four tasks, the roughly 20 files they change, or the flaiover tiers (vitest, svelte-check) that each task and the close-out run. Delivery is 2h from the story's start at 2026-12-07T20:02Z.
- Cost of delay 12.50 USD a week, as `flai cod` gives it: the operator's 5m of time lost per 168h cycle, at 150 USD an hour, 1 cycle a week. It stands, because nothing in the story or a thread gives a reason to change it.
- No `after`: the story reads nothing another open story writes.

### Accepted by the orchestrator

- Verified: e8538abc778ba6c4859fe9f7ee31cd82af4222a8
- At: 2026-12-07T20:32:45Z

Verdict: pass at e8538abc778ba6c4859fe9f7ee31cd82af4222a8
- 1: flaiover/src/lib/projectlinks.ts, flaiover/src/routes/+layout.svelte, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/new/+page.svelte, flaiover/src/routes/adrs/new/+page.svelte, flaiover/src/routes/login/+page.svelte, flaiover/src/routes/charts/+page.ts, flaiover/src/lib/server/inbox.ts, flaiover/src/lib/server/auth.ts, flaiover/src/hooks.server.ts
- 2: flaiover/src/routes/+layout.svelte, flaiover/src/lib/projectlinks.ts, flaiover/src/lib/sitemenu.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md
