---
id: T-4155
type: task
nature: improvement
title: Add the dashboard routes that file, bump, and close an issue through flai's host methods
status: done
parent: S-0982
owner: alex
created: 2026-12-17T08:30:49Z
updated: 2026-12-17T14:39:01Z
transitions:
  - to: ready
    at: 2026-12-17T14:35:53Z
    by: agent-S-0982
  - to: in-progress
    at: 2026-12-17T14:35:53Z
    by: agent-S-0982
  - to: done
    at: 2026-12-17T14:39:01Z
    by: agent-S-0982
stream: S-0982
tags: [dashboard]
touches: [flaiover/src/routes/api/issues/+server.ts, "flaiover/src/routes/api/issues/[id]/bump/+server.ts", "flaiover/src/routes/api/issues/[id]/close/+server.ts", flaiover/src/routes/api/issues/issues.test.ts, flaiover/src/lib/issues.ts, flaiover/src/lib/issues.test.ts]
usage:
  source: log
  seconds: 188
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 22
      output: 5997
      cache_read: 1454613
      cache_write: 44831
      cost: 0.7054
---
# T-4155 Add the dashboard routes that file, bump, and close an issue through flai's host methods

## Work

flai on the host already offers `issue.new`, `issue.bump`, and `issue.close` (`flai/internal/hostapi/writes_items.go`, S-0275), and `flaiover/src/lib/server/agent.ts` lists them, but no dashboard route calls them. Add three routes that call them with `repo().write`, as `flaiover/src/routes/api/issues/[id]/story/+server.ts` calls `issue.story`:

- `POST /api/issues` with `{ title, class, story?, cost?, note? }` runs `issue.new`, beside the existing `GET` in `flaiover/src/routes/api/issues/+server.ts`.
- `POST /api/issues/:id/bump` with `{ story?, cost?, note? }` runs `issue.bump`, in a new `flaiover/src/routes/api/issues/[id]/bump/+server.ts`.
- `POST /api/issues/:id/close` with `{ reason }` runs `issue.close`, in a new `flaiover/src/routes/api/issues/[id]/close/+server.ts`.

Each returns flai's answer, the issue with `committed`, `commit`, and `commit_error`, and the warnings as `log`. Each passes flai's refusals through as the story route does.

In `flaiover/src/lib/issues.ts`, add the issue classes the form offers, `defect`, `blocker`, `efficiency`, and `impression`, as `flai/internal/issues/issues.go` names them in `Classes`. Add the type of the answer the three routes return. Test both in `flaiover/src/lib/issues.test.ts`.

This task waits for none: the host methods exist.

## Done when

- `flaiover/src/routes/api/issues/issues.test.ts` posts to each of the three routes and checks the host method and the params it sends, the answer it returns, and that a refusal of flai's reaches the caller with its words.
- `flai test` passes on the changed paths.

## Notes
