---
id: T-4330
type: task
nature: feature
title: The dashboard's upgrade client and its API routes read and drive a session
status: done
parent: S-1020
owner: alex
created: 2026-12-19T19:43:37Z
updated: 2026-12-20T04:07:30Z
transitions:
  - to: ready
    at: 2026-12-20T04:00:10Z
    by: agent-S-1020
  - to: in-progress
    at: 2026-12-20T04:00:11Z
    by: agent-S-1020
  - to: done
    at: 2026-12-20T04:07:30Z
    by: agent-S-1020
stream: S-1020
tags: [dashboard]
touches: [flaiover/src/lib/upgrade.ts, flaiover/src/lib/upgrade.test.ts, flaiover/src/routes/api/upgrade/+server.ts, flaiover/src/routes/api/upgrade/file/+server.ts, flaiover/src/routes/api/upgrade/upgrade.test.ts, flaiover/src/lib/server/repo.ts]
usage:
  source: log
  seconds: 439
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 83
      output: 29999
      cache_read: 5546782
      cache_write: 124012
      cost: 2.4403
---
# T-4330 The dashboard's upgrade client and its API routes read and drive a session

## Work

In `flaiover/src/lib/upgrade.ts`, type a session, a file's lines with their classes, and its blocks as S-1019's methods answer them, and map each class to its colour role and icon as S-1015's ADR fixes them. Add `flaiover/src/routes/api/upgrade/+server.ts` (GET `upgrade.status`; POST start, approve, finish, abandon) and `flaiover/src/routes/api/upgrade/file/+server.ts` (GET `upgrade.file`), calling the host through `flaiover/src/lib/server/repo.ts`, passing flai's refusals through verbatim. Test the mapping and the routes. It waits for no task: it builds on S-1019's methods.

## Done when

The routes answer and drive a session against a mocked host, and every class maps to a colour and an icon, under tests.

## Notes
