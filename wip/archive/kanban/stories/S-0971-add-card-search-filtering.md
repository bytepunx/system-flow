---
id: S-0971
type: story
nature: feature
title: Add card search filtering
status: done
owner: alex
created: 2026-12-16T05:05:34Z
updated: 2026-12-16T06:02:03Z
transitions:
  - to: ready
    at: 2026-12-16T05:05:35Z
    by: alex
  - to: in-progress
    at: 2026-12-16T05:05:44Z
    by: agent-S-0971
  - to: review
    at: 2026-12-16T05:59:54Z
    by: agent-S-0971
  - to: done
    at: 2026-12-16T06:02:03Z
    by: orchestrator
tags: [dashboard, cli]
touches: [flaiover/src, flai/cmd, flai/internal/workitem/match.go, flai/internal/workitem/match_test.go, flai/internal/hostapi/searching.go, flai/internal/hostapi/searching_test.go, flai/internal/guard/guard_tables.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/repo.ts, flaiover/src/routes/api/board/search/+server.ts, flaiover/src/routes/api/board/search/search.test.ts, flaiover/src/lib/boardsearch.svelte.ts, flaiover/src/lib/boardsearch.svelte.test.ts, flaiover/src/lib/components/CardSearch.svelte, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, design/components/flaiover/src/lib/components/CardSearch.examples.json, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/tech/search.md, docs/users/flaiover.md, design/issues/I-0480-flaiover-e2e-board-layout-e2e-ts-fails-because-its-faked-board-answer-has-no.md, design/issues/summary.md, docs/users/flai.md, flai/internal/hostapi/timing_test.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3259
  priced_by: harness
  turns:
    - day: 2026-12-16
      test_runs: 1
      hand_edits: 1
      work: 35
  models:
    - model: claude-opus-5-5
      input: 3337
      output: 45800
      cache_read: 7770495
      cache_write: 444156
      cost: 6.033
  strategic:
    - kind: orchestrator
      seconds: 198
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 37
          output: 341
          cache_read: 1214859
          cache_write: 260365
          cost: 0.5251
        - model: claude-sonnet-5-5
          input: 10
          output: 96
          cache_read: 109769
          cache_write: 40667
          cost: 0.1263
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: alex
    at: 2026-12-16T05:05:34Z
  value: 37.5
  by: planner-S-0971
  at: 2026-12-16T05:08:55Z
forecast:
  duration: 1h15m
  delivery: 2026-12-16T06:21:00Z
  basis: "flai forecast's 48m (118 s a unit times size 24) raised to 1h15m, since S-0869, the epic filter, took 35m for a smaller change of the same shape, and this one adds a host API method and a debounced dashboard control; delivery counts from the start at 05:06Z."
  by: planner-S-0971
  at: 2026-12-16T05:08:55Z
---
# S-0971 Add card search filtering

## Goal

In boards with a lot of stories, it is difficult to locate the one you are looking for.

Add a search filter beneath the epic filter in the `Legends, filters and agent activity` pane that actively filters stories based on what has been typed. Match against the entire markdown document so that any hits on the card id, title, body, associated stories, tasks, or notes can be made. If the epic filter has been set, these two filters should both take effect.

## Acceptance criteria
- [x] a search criteria bar appears below/after the epic filter
- [x] as the user types, after a brief debounce period, run a search for their entries and hide all cards not matching the cards searched for
- [x] the epic filter, type filter, and nature filter should all still be in effect against whatever cards might match the search bar's contents

## Tasks
- T-4111 flai answers items.match, the work items whose markdown holds every word typed
- T-4112 The board's filter pane has a search box that hides the cards not matching what is typed

## Notes

### Planning

The story's agent wrote T-4111 and T-4112 when it started the story. The planner revisited both and changed neither: their touches name the files the work changes, and T-4112's `after` on T-4111 is the output it reads, the `items.match` method its route asks.

Touches, and where each came from:

- `flaiover/src` and `flai/cmd`: declared by the operator, kept as declared. Both are folders. `flaiover/src` stays because the dashboard work may add files there that no task names yet; in the story's claim the tasks' files below it replace it (ADR-0096). `flai/cmd` stays because the operator declared it, though no task names a file below it: the match lives in `flai/internal`, and a `flai board --search` flag, the only change it would hold, is proposed on the plan's thread rather than planned.
- `flai/internal/workitem/match.go`, `flai/internal/workitem/match_test.go`: T-4111, layout. The board's cards carry no body, so the match over a card's whole markdown file runs in flai, beside the board view's epic filter (S-0869).
- `flai/internal/hostapi/searching.go`, `flai/internal/hostapi/searching_test.go`, `flai/internal/guard/guard_tables.go`: T-4111, co-change and layout. The new read method joins `search.query` and the guard's `HostAPIReads`.
- `flaiover/src/lib/server/agent.ts`: T-4111, co-change. `REQUIRED_METHODS` lists every method the dashboard asks, and `flai/internal/hostapi/contract_test.go` keeps it in step with flai's table.
- `design/system/flai-cli.md`, `design/tech/search.md`: T-4111, design. `flai touches suggest` ranks `flai-cli.md` among the files most often changed with the declared folders.
- `flaiover/src/lib/server/repo.ts`, `flaiover/src/routes/api/board/search/+server.ts`, `flaiover/src/routes/api/board/search/search.test.ts`: T-4112, layout, after `flaiover/src/routes/api/search/+server.ts`.
- `flaiover/src/lib/boardsearch.svelte.ts`, `flaiover/src/lib/boardsearch.svelte.test.ts`, `flaiover/src/lib/components/CardSearch.svelte`, `design/components/flaiover/src/lib/components/CardSearch.examples.json`: T-4112, layout, after `flaiover/src/lib/boardepic.svelte.ts` and `flaiover/src/lib/components/EpicFilter.svelte`, with the component's examples file `flai check` asks for.
- `flaiover/src/routes/board/+page.svelte`, `flaiover/src/routes/board/board.svelte.test.ts`: T-4112, layout. The page holds the controls pane and the cards filter that the type, nature, and epic filters already share.
- `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`: T-4112, co-change and design. They describe the board's controls pane and the dashboard's API.

Figures:

- Forecast: `flai forecast` gave 48m, 118 s a unit of size over 178 done feature stories times size 24 (3 criteria, 21 touches). Raised to 1h15m, delivery 2026-12-16T06:21:00Z from the start at 05:06Z. S-0869, the epic filter, took 35m for a smaller change of the same shape, and this story adds a host API method and a debounced dashboard control that drops late answers.
- Cost of delay: `flai cod` gave 37.50 USD a week from the operator's input of 15m lost a 168h cycle at 150 USD an hour, written as given. The story is in progress, so the value orders nothing now.

No `after`: the story reads no other story's output.

### Accepted by the orchestrator

- Verified: 86a8c14172eb294b2bbb97bf410f5f0013169d00
- At: 2026-12-16T06:02:03Z

Verdict: accept; all three criteria are met at 86a8c14172eb294b2bbb97bf410f5f0013169d00, with no defect found that stops acceptance.

- 1: flaiover/src/lib/components/CardSearch.svelte, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts
- 2: flaiover/src/lib/boardsearch.svelte.ts, flaiover/src/lib/boardsearch.svelte.test.ts, flaiover/src/routes/api/board/search/+server.ts, flaiover/src/lib/server/repo.ts, flai/internal/hostapi/searching.go, flai/internal/workitem/match.go, flai/internal/workitem/match_test.go, flaiover/src/routes/board/+page.svelte
- 3: flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts
