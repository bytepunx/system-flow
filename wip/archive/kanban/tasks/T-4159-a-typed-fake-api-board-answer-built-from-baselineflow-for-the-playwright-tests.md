---
id: T-4159
type: task
nature: remediation
title: A typed fake /api/board answer built from baselineFlow for the Playwright tests
status: done
parent: S-0992
owner: alex
created: 2026-12-17T08:31:08Z
updated: 2026-12-17T11:34:57Z
transitions:
  - to: ready
    at: 2026-12-17T11:28:11Z
    by: agent-S-0992
  - to: in-progress
    at: 2026-12-17T11:28:12Z
    by: agent-S-0992
  - to: done
    at: 2026-12-17T11:34:57Z
    by: agent-S-0992
stream: S-0992
tags: [flaiover, e2e]
touches: [flaiover/src/lib/board.fixture.ts]
usage:
  source: log
  seconds: 405
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 24
      output: 4130
      cache_read: 2629034
      cache_write: 61851
      cost: 1.1033
---
# T-4159 A typed fake /api/board answer built from baselineFlow for the Playwright tests

## Work

Add `flaiover/src/lib/board.fixture.ts`, test support that the application never imports, beside `lanes.fixture.ts`. It exports a function that builds an `/api/board` answer from `baselineFlow` and the cards it is given per lane, with `wip_limits`, `order`, and `writable`. The answer is declared as `Board` from `./server/board`, so svelte-check fails when `Board` gains a required field the fake lacks, which is the drift I-0480 records.

Use relative imports only (`./lanes.fixture`, `type` imports from `./server/board` and `./lanes`). Playwright does not resolve SvelteKit's `$lib` alias, and the e2e files import this module by its path.

Its header comment says what it is for and which e2e files read it. This task waits for none.

## Done when

- `flaiover/src/lib/board.fixture.ts` exists, imports nothing through `$lib`, and its answer is typed `Board`.
- `flai test flaiover/src/lib/board.fixture.ts` passes, svelte-check and flaiover-lint included.

## Notes
