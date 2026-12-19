---
id: T-4330
type: task
nature: feature
title: The dashboard's upgrade client and its API routes read and drive a session
status: backlog
parent: S-1020
owner: alex
created: 2026-12-19T19:43:37Z
updated: 2026-12-19T19:43:37Z
transitions: []
stream: S-1020
tags: [dashboard]
touches: [flaiover/src/lib/upgrade.ts, flaiover/src/lib/upgrade.test.ts, flaiover/src/routes/api/upgrade/+server.ts, flaiover/src/routes/api/upgrade/file/+server.ts, flaiover/src/lib/server/repo.ts]
---
# T-4330 The dashboard's upgrade client and its API routes read and drive a session

## Work

In `flaiover/src/lib/upgrade.ts`, type a session, a file's lines with their classes, and its blocks as S-1019's methods answer them, and map each class to its colour role and icon as S-1015's ADR fixes them. Add `flaiover/src/routes/api/upgrade/+server.ts` (GET `upgrade.status`; POST start, approve, finish, abandon) and `flaiover/src/routes/api/upgrade/file/+server.ts` (GET `upgrade.file`), calling the host through `flaiover/src/lib/server/repo.ts`, passing flai's refusals through verbatim. Test the mapping and the routes. It waits for no task: it builds on S-1019's methods.

## Done when

The routes answer and drive a session against a mocked host, and every class maps to a colour and an icon, under tests.

## Notes
