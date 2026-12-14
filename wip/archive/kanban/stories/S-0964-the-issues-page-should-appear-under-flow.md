---
id: S-0964
type: story
nature: improvement
title: The Issues page should appear under Flow
status: done
owner: alex
created: 2026-12-14T20:21:34Z
updated: 2026-12-14T20:40:56Z
transitions:
  - to: ready
    at: 2026-12-14T20:21:34Z
    by: alex
  - to: in-progress
    at: 2026-12-14T20:28:15Z
    by: agent-S-0964
  - to: review
    at: 2026-12-14T20:37:21Z
    by: agent-S-0964
  - to: done
    at: 2026-12-14T20:40:56Z
    by: orchestrator
tags: [dashboard]
topics: [navigation]
touches: [flaiover/src, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 553
  priced_by: harness
  turns:
    - day: 2026-12-14
      ceremony: 2
      work: 92
  models:
    - model: claude-opus-5-5
      input: 200
      output: 24152
      cache_read: 23766757
      cache_write: 279882
      cost: 7.4762
  strategic:
    - kind: planner
      seconds: 118
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 110
          output: 527
          cache_read: 4724757
          cache_write: 249178
          cost: 0.3397
        - model: claude-opus-5-5
          input: 110
          output: 13842
          cache_read: 7093881
          cache_write: 417875
          cost: 2.7946
    - kind: orchestrator
      seconds: 87
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 40
          output: 324
          cache_read: 1863788
          cache_write: 125110
          cost: 0.7033
cost_of_delay:
  inputs:
    penalty_per_week: 0
    by: alex
    at: 2026-12-14T20:21:34Z
  value: 0
  by: planner-S-0964
  at: 2026-12-14T20:29:08Z
forecast:
  duration: 30m
  delivery: 2026-12-14T20:58:00Z
  basis: "flai forecast's 3m (49 s per unit of size over 73 done small improvement stories, size 3) raised to 30m: two tasks, one moving an entry in sitemenu.ts and fixing its tests, one rewriting four lines of design and user docs, and the close-out's flaiover test and lint tiers alone take several minutes; delivery counts from the start at 20:28."
  by: planner-S-0964
  at: 2026-12-14T20:29:08Z
---
# S-0964 The Issues page should appear under Flow

## Goal

Issues should appear under Flow directly under the Inbox. Forcing the operator to expand Documentation to interact with a part of the system that generates remediation stories is tedious and likely surprising given that they're an essential part of managing a project's flow.

## Acceptance criteria
- [x] Issues no longer appears under Documentation
- [x] Issues appears in the Flow section positioned directly after Inbox

## Tasks
- T-4070 Move the Issues page from the Documentation group to Flow, after Inbox
- T-4071 Move the Issues page from the rail's Documentation group to Flow, after Inbox
- T-4072 Say in the dashboard's design and user docs that Issues is in the rail's Flow group

## Notes

### Planning

Touches:

- `flaiover/src`: declared by the operator, kept. It is a folder touch, kept because the story declared it; its tasks name every file the plan expects, so the claim narrows to them (ADR-0096).
- `flaiover/src/lib/sitemenu.ts`: layout. `SITE_MENU` defines the rail's groups; the `issues` page, path `/docs/design/issues`, sits in the Documentation group and moves to the Flow group after `inbox`. `locate` walks groups in order and Flow comes first, so `/docs/design/issues/...` then locates in Flow, ahead of Documentation's `also: ['/docs']`.
- `flaiover/src/lib/sitemenu.test.ts`: layout. It asserts each group's pages and hrefs, `locate` on the issues paths in group `documentation`, and Flow's pages by index (`pages[3]` Charts, `pages[4]` Workflow), each of which moves by one.
- `design/system/flaiover-dashboard.md`: design. The rail table's Flow and Documentation rows, and the `/docs/<path>` row's "the rail's Documentation › Issues entry".
- `docs/users/flaiover.md`: design. The rail table's Flow and Documentation rows, and the Docs section's "opens it at three places".
- `flai touches suggest` listed co-change files from the whole of `flaiover/src` (host API, serve actions); none bears on the rail, so none was taken.

Figures:

- Forecast: flai's 3m raised to 30m, as its basis says: two small tasks and the close-out's flaiover tiers.
- Cost of delay: value 0 USD a week, as `flai cod` gives from the operator's one input, a penalty of 0 a week, with no revenue or time lost given. Kept as the operator's inputs give it.

### Accepted by the orchestrator

- Verified: e1c92e1d90c7cc01b1e8f46bfcc841a7265dc8a9
- At: 2026-12-14T20:40:56Z

Verdict: pass at e1c92e1d90c7cc01b1e8f46bfcc841a7265dc8a9
- 1: flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md
- 2: flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md
