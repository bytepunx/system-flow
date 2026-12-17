---
id: T-4165
type: task
nature: remediation
title: board-layout.e2e.ts and project-switcher.e2e.ts fake the board with the typed fixture, and both pass in Playwright
status: done
parent: S-0992
owner: alex
created: 2026-12-17T08:31:17Z
updated: 2026-12-17T11:38:49Z
transitions:
  - to: ready
    at: 2026-12-17T11:35:23Z
    by: agent-S-0992
  - to: in-progress
    at: 2026-12-17T11:35:24Z
    by: agent-S-0992
  - to: done
    at: 2026-12-17T11:38:49Z
    by: agent-S-0992
stream: S-0992
tags: [flaiover, e2e]
touches: [flaiover/e2e/board-layout.e2e.ts, flaiover/e2e/project-switcher.e2e.ts]
after: [T-4159]
usage:
  source: log
  seconds: 205
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 12
      output: 1980
      cache_read: 1260677
      cache_write: 29659
      cost: 0.5291
---
# T-4165 board-layout.e2e.ts and project-switcher.e2e.ts fake the board with the typed fixture, and both pass in Playwright

## Work

First reproduce I-0480 at the story's base: run `scripts/flaiover-e2e.sh e2e/board-layout.e2e.ts e2e/project-switcher.e2e.ts` and record in this task's Notes which tests fail and the first line of each failure. Both board-layout tests, at 390px and 1440px, are expected to fail. Note whether project-switcher's `/board` checks fail too: its fake is an empty board with no lanes, so they may pass only because no lane renders.

Then replace the literal `board` objects in `flaiover/e2e/board-layout.e2e.ts` (one story in each lane) and `flaiover/e2e/project-switcher.e2e.ts` (an empty board) with answers from the fixture T-4159 adds, imported by its relative path, keeping what each test fakes the same. Take `STATES` in board-layout from the fixture's lanes rather than a list of its own where that keeps the test as readable. Update each file's header comment where it describes the faked answer.

Run the same command again; every test in both files passes. It waits for T-4159 because it imports the module that task adds.

## Done when

- Neither e2e file holds a board literal of its own; both take their `/api/board` answer from `flaiover/src/lib/board.fixture.ts`.
- The Notes record the failing run before the change and the passing run after it.
- `flai test flaiover/e2e/board-layout.e2e.ts flaiover/e2e/project-switcher.e2e.ts` passes.

## Notes

- Before, at the story's base (0482c27fe): `scripts/flaiover-e2e.sh e2e/board-layout.e2e.ts e2e/project-switcher.e2e.ts` ran 6 tests, 2 failed, 4 passed, exit 1.
  - `board-layout.e2e.ts` at 390px: `expect(locator).toBeVisible() failed` on `[data-testid="lanes"]`, which resolved to an empty, hidden `div`.
  - `board-layout.e2e.ts` at 1440px: `expect(locator).toBeVisible() failed` on `section[data-lane="backlog"]`: element(s) not found.
  - `project-switcher.e2e.ts`: all four passed, `/board` included. Its checks read only the top bar's select, so they passed with no lane rendered.
- After: the same command ran 6 tests, 6 passed, exit 0. `board-layout.e2e.ts` takes `STATES` from the fixture's `boardStates`, its cards from `boardCard`, and its answer from `fakeBoard`; `project-switcher.e2e.ts` takes `fakeBoard()`. The fake's WIP limits are now the baseline lanes' own (ready 5, in-progress 2, review 3) where the literal gave in-progress 3 and review 2; no test reads them.
- `flai test` on both files: flaiover-lint passed.
