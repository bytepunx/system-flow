---
id: S-0992
type: story
nature: remediation
title: flaiover/e2e/board-layout.e2e.ts fails because its faked board answer has no lanes or transitions, which the board has read since S-0753
status: done
owner: alex
created: 2026-12-17T08:26:35Z
updated: 2026-12-17T11:45:04Z
transitions:
  - to: ready
    at: 2026-12-17T08:34:13Z
    by: assistant-c-20261217T082810Z-f9ac7c
  - to: in-progress
    at: 2026-12-17T11:27:07Z
    by: agent-S-0992
  - to: review
    at: 2026-12-17T11:43:32Z
    by: agent-S-0992
  - to: done
    at: 2026-12-17T11:45:04Z
    by: orchestrator
tags: [flaiover, e2e]
topics: [testing]
touches: [flaiover/src/lib/board.fixture.ts, flaiover/e2e/board-layout.e2e.ts, flaiover/e2e/project-switcher.e2e.ts, design/issues/I-0480-flaiover-e2e-board-layout-e2e-ts-fails-because-its-faked-board-answer-has-no.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 993
  priced_by: harness
  turns:
    - day: 2026-12-17
      ceremony: 1
      work: 46
  models:
    - model: claude-opus-5-5
      input: 102
      output: 17440
      cache_read: 11102898
      cache_write: 261207
      cost: 4.6594
  strategic:
    - kind: orchestrator
      seconds: 101
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 24
          output: 194
          cache_read: 830123
          cache_write: 120201
          cost: 0.3428
        - model: claude-sonnet-5-5
          input: 4
          output: 44
          cache_read: 14156
          cache_write: 30098
          cost: 0.0372
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: flai
    at: 2026-12-17T08:26:35Z
  value: 37.5
  by: planner-S-0992
  at: 2026-12-17T08:30:56Z
forecast:
  duration: 45m
  delivery: 2026-12-17T12:32:00Z
  basis: "Its own forecast of 45m; 2nd in the pull order with an in-progress limit of 2, behind S-0981, S-0991 and S-0988."
  by: flai
  at: 2026-12-17T10:12:30Z
finalized:
  by: system-flow
  at: 2026-12-17T08:34:05Z
---
# S-0992 flaiover/e2e/board-layout.e2e.ts fails because its faked board answer has no lanes or transitions, which the board has read since S-0753

## Goal

This story remediates [I-0480](../../../design/issues/I-0480-flaiover-e2e-board-layout-e2e-ts-fails-because-its-faked-board-answer-has-no.md), "flaiover/e2e/board-layout.e2e.ts fails because its faked board answer has no lanes or transitions, which the board has read since S-0753". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0480 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0480 is closed with `flai issue close I-0480 --reason` saying what fixed it

## Tasks
- T-4159 A typed fake /api/board answer built from baselineFlow for the Playwright tests
- T-4165 board-layout.e2e.ts and project-switcher.e2e.ts fake the board with the typed fixture, and both pass in Playwright
- T-4170 Close I-0480 naming the typed board fixture that fixed it

## Notes

Cost of delay inputs set by flai from I-0480. time_lost_per_cycle 15m: 15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-16T05:39:35Z, 1.1 days before this story; under one cycle counts as one).

### Planning

Proposed remedy. The cause is that the Playwright tests fake `/api/board` with untyped object literals that nothing checks: `flaiover/e2e/` is outside svelte-check's include list and no `flai test` tier or close-out runs Playwright, so when S-0753 made `lanes` and `transitions` part of `Board` (`flaiover/src/lib/server/board.ts`) the fakes went stale silently. The remedy is one typed fake: a test-support module `flaiover/src/lib/board.fixture.ts` that builds an `/api/board` answer from `baselineFlow` (`flaiover/src/lib/lanes.fixture.ts`) and is declared as `Board`, so svelte-check, which runs whenever a file under `flaiover/src` changes, fails the next time `Board` gains a required field. Both e2e files that fake the board, `board-layout.e2e.ts` and `project-switcher.e2e.ts`, then take their answer from it. The reproduction is the e2e run itself: both board-layout tests fail at main and pass after the change.

Touches, each file named:

- `flaiover/src/lib/board.fixture.ts`: design, new file; the typed fake board, beside `lanes.fixture.ts`.
- `flaiover/e2e/board-layout.e2e.ts`: design, named by I-0480.
- `flaiover/e2e/project-switcher.e2e.ts`: layout; it fakes `/api/board` with the same stale shape (an empty board with no lanes), found by reading `flaiover/e2e/`.
- `design/issues/I-0480-…md` and `design/issues/summary.md`: design; closing the issue writes both.
- `flai touches suggest S-0992` listed nothing, since the story declared no touches.

No folder touch. No `after`: the story reads nothing another open story writes.

Figures:

- Forecast: flai gave 7m from the median of 32 small remediation stories at size 2. Raised to 45m, because the work runs a vite build and Playwright's Chromium twice (to reproduce, then to confirm) and the close-out runs the flaiover tier. Delivery moved later by the same 38m.
- Cost of delay: 37.50 USD a week, as `flai cod` gives it from the inputs flai set from I-0480 (15m lost per 168h cycle at 150 USD an hour). It stands: nothing in the story argues for another figure.

### Accepted by the orchestrator

- Verified: aac0fc25dfab9e63a762c7f810c1902ebd43ec2e
- At: 2026-12-17T11:45:04Z

Verdict: pass at aac0fc25dfab9e63a762c7f810c1902ebd43ec2e
- 1: flaiover/src/lib/board.fixture.ts, flaiover/e2e/board-layout.e2e.ts, flaiover/e2e/project-switcher.e2e.ts
- 2: design/issues/I-0480-flaiover-e2e-board-layout-e2e-ts-fails-because-its-faked-board-answer-has-no.md, design/issues/summary.md
