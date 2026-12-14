---
id: S-0961
type: story
nature: improvement
title: flai serve asks for rebase and resolve of a story in review that an open thread holds, so S-0940 ran six more close-outs, integration tier and all, while it could not be accepted
status: done
owner: alex
created: 2026-12-14T20:13:58Z
updated: 2026-12-14T22:47:37Z
transitions:
  - to: ready
    at: 2026-12-14T20:35:38Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-14T21:53:43Z
    by: agent-S-0961
  - to: review
    at: 2026-12-14T22:46:04Z
    by: agent-S-0961
  - to: done
    at: 2026-12-14T22:47:37Z
    by: orchestrator
tags: [flai, serve]
topics: [review]
touches: [flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/preview/orchestrator.go, design/adrs, design/adrs/README.md, design/system/flai-cli.md, docs/users/flai.md, design/issues/I-0474-flai-serve-asks-for-rebase-and-resolve-of-a-story-in-review-that-an-open-thread.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3149
  priced_by: harness
  turns:
    - day: 2026-12-14
      ceremony: 6
      work: 47
  subagents:
    - type: general-purpose
      runs: 2
      calls: 26
      cost: 0.6559
      last: 2026-12-14T21:56:04Z
  models:
    - model: claude-opus-5-5
      input: 176
      output: 32622
      cache_read: 14780424
      cache_write: 535230
      cost: 7.1305
  strategic:
    - kind: planner
      seconds: 18
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 18
          output: 4777
          cache_read: 1698278
          cache_write: 49038
          cost: 0.8348
    - kind: orchestrator
      seconds: 154
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 49
          output: 374
          cache_read: 1764118
          cache_write: 245213
          cost: 0.7108
        - model: claude-sonnet-5-5
          input: 6
          output: 43
          cache_read: 44415
          cache_write: 34446
          cost: 0.0667
    - kind: analyzer
      seconds: 98
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 6
          output: 5231
          cache_read: 623054
          cache_write: 28285
          cost: 0.7865
        - model: claude-haiku-5-5
          input: 33
          output: 12547
          cache_read: 2158055
          cache_write: 43062
          cost: 0.1387
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h45m
    by: flai
    at: 2026-12-14T20:13:58Z
  value: 262.5
  by: planner-S-0961
  at: 2026-12-14T20:35:03Z
forecast:
  duration: 1h
  delivery: 2026-12-14T23:17:00Z
  basis: "Its own forecast of 1h; 2nd in the pull order with an in-progress limit of 2, behind S-0960, S-0963 and S-0962."
  by: flai
  at: 2026-12-14T20:42:02Z
finalized:
  by: orchestrator
  at: 2026-12-14T20:35:32Z
---
# S-0961 flai serve asks for rebase and resolve of a story in review that an open thread holds, so S-0940 ran six more close-outs, integration tier and all, while it could not be accepted

## Goal

This story remediates [I-0474](../../../design/issues/I-0474-flai-serve-asks-for-rebase-and-resolve-of-a-story-in-review-that-an-open-thread.md), "flai serve asks for rebase and resolve of a story in review that an open thread holds, so S-0940 ran six more close-outs, integration tier and all, while it could not be accepted", which the analysis in [2026-12-14-all.md](../../../design/analysis/2026-12-14-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0474 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0474 is closed with `flai issue close I-0474 --reason` saying what fixed it

## Tasks
- T-4081 Record in an ADR that flai serve asks for no rebase and resolve of a story in review an open thread holds
- T-4082 Skip a story in review an open thread holds in flai serve's own rebase and resolve request, with a test of S-0940's case
- T-4084 Say in flai-cli.md and the user guide that flai serve's own rebase and resolve leaves a story an open thread holds
- T-4085 Close I-0474 with what fixed it

## Notes

The analyzer found I-0474: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0474. time_lost_per_cycle 1h45m carried over from I-0474's Impact section. Its Impact time_lost_per_cycle was taken rather than the 1h45m derived from its cost and count.

Strategic usage carried over from I-0474: analyzer 1m38s, 0.9252 USD.

### Planning

The proposed fix, from I-0474's instances: flai serve's own rebase and resolve request (`lookBehind` in `flai/internal/serve/autoresolve.go`, ADR-0338 §1) skips a story in review while a thread on it or one of its tasks is open or answered, by the rule the acceptance preview's `thread_open` and `own_thread_open` blockers use (`flai/internal/preview/orchestrator.go`, step 4). The skip records no head, so the first look after the thread is resolved asks once, at main's head then: one job where S-0940 ran six. The orchestrator's `resolve` already refuses such a story (ADR-0331); this makes flai serve's own request agree with it. A new ADR refines ADR-0338 §1's skip list.

Touches (the story declared none, so all are predicted):

- Co-change: `flai touches suggest S-0961` from `autoresolve.go` listed only `autoresolve_test.go`; S-0867, which wrote both, changed them together.
- Layout: `flai/internal/preview/orchestrator.go` holds the acceptance's thread rule, which T-4082 shares with `lookBehind`.
- Design: `design/system/flai-cli.md`, Rebase and resolve on its own (S-0867), The request, lists the skips; `docs/users/flai.md` lists them in the paragraph on flai serve's own request. Both name ADR-0338.
- Design: `design/adrs/README.md`, the ADR index the new ADR joins.
- Design: the I-0474 issue file and `design/issues/summary.md`, which `flai issue close` changes.
- `design/adrs`: a folder touch, kept because the story adds one ADR whose number and slug `flai adr new` gives only when it is written, so no task can name the file yet. A new file there conflicts with no other branch.

Forecast: `flai forecast` gave 24m (129 s per size unit over 50 medium improvement stories, size 11). Raised to 1h: the story writes an ADR, a code change with two tests, and two doc sections, and its close-out runs the integration tier, which alone took 13m58s on S-0940. Delivery follows from its place in the pull order.

Cost of delay: `flai cod` gives 262.50 USD a week from the operator's input, time_lost_per_cycle 1h45m, at 150 USD an hour over one 168h cycle a week. It stands: I-0474 records one instance of 1h45m of close-out time in a week, and S-0905's seven asks the same week reused their tiers and cost little.

No `after`: the story reads no other story's output.

### Accepted by the orchestrator

- Verified: 3b6deec6710db75ce66037e31a95197a495f0b41
- At: 2026-12-14T22:47:37Z

Verdict: pass. Both criteria met; close-out passed at 3b6deec, every changed file under the story's touches.
- 1: flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/preview/orchestrator.go, design/adrs/0376-flai-serve-asks-for-no-rebase-and-resolve-of-its-own-for-a-story-in-review-that.md, design/adrs/README.md, design/system/flai-cli.md, docs/users/flai.md
- 2: design/issues/I-0474-flai-serve-asks-for-rebase-and-resolve-of-a-story-in-review-that-an-open-thread.md, design/issues/summary.md
