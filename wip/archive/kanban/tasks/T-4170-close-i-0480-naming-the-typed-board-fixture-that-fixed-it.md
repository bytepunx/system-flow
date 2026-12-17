---
id: T-4170
type: task
nature: remediation
title: Close I-0480 naming the typed board fixture that fixed it
status: done
parent: S-0992
owner: alex
created: 2026-12-17T08:31:22Z
updated: 2026-12-17T11:39:13Z
transitions:
  - to: ready
    at: 2026-12-17T11:39:06Z
    by: agent-S-0992
  - to: in-progress
    at: 2026-12-17T11:39:06Z
    by: agent-S-0992
  - to: done
    at: 2026-12-17T11:39:13Z
    by: agent-S-0992
stream: S-0992
tags: [flaiover, e2e]
touches: [design/issues/I-0480-flaiover-e2e-board-layout-e2e-ts-fails-because-its-faked-board-answer-has-no.md, design/issues/summary.md]
after: [T-4165]
usage:
  source: log
  seconds: 7
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 7
      output: 1229
      cache_read: 782367
      cache_write: 18406
      cost: 0.3283
---
# T-4170 Close I-0480 naming the typed board fixture that fixed it

## Work

Run `flai issue close I-0480 --reason "<reason>"` in the story's worktree. The reason says that the e2e fakes of `/api/board` now come from `flaiover/src/lib/board.fixture.ts`, built from `baselineFlow` and typed `Board`, so svelte-check fails when the board's answer gains a field they lack, and that both board-layout tests pass in Playwright again. It waits for T-4165 because the reason cites that task's passing run.

## Done when

- `flai issue show I-0480` reads closed with that reason.
- `design/issues/summary.md` no longer lists I-0480 as open.

## Notes
