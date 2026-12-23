---
id: T-4364
type: task
nature: feature
title: Read and write a story's rebase merge from the dashboard's server through S-1027's host methods
status: done
parent: S-1028
owner: alex
created: 2026-12-22T14:02:08Z
updated: 2026-12-23T01:05:11Z
transitions:
  - to: ready
    at: 2026-12-23T00:45:07Z
    by: agent-S-1028
  - to: in-progress
    at: 2026-12-23T00:45:07Z
    by: agent-S-1028
  - to: done
    at: 2026-12-23T01:05:11Z
    by: agent-S-1028
stream: S-1028
tags: [dashboard]
touches: [flaiover/src/lib/merge.ts, flaiover/src/lib/merge.test.ts, flaiover/src/lib/server/repo.ts, "flaiover/src/routes/api/merge/[id]/+server.ts", "flaiover/src/routes/api/merge/[id]/file/+server.ts", "flaiover/src/routes/api/merge/[id]/block/+server.ts", flaiover/src/routes/api/merge/merge.test.ts]
usage:
  source: log
  seconds: 1204
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 247
      output: 22023
      cache_read: 3449306
      cache_write: 117941
      cost: 1.8405
  strategic:
    - kind: orchestrator
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 5
          cache_read: 15728
          cache_write: 413
          cost: 0.006
---
# T-4364 Read and write a story's rebase merge from the dashboard's server through S-1027's host methods

## Work

S-1028 criteria 1 and 2, server side: the routes the merge page reads and writes. They follow `routes/api/upgrade` (S-1019), for one story.

- Add `repo()` methods in `flaiover/src/lib/server/repo.ts` that call the host methods S-1027 adds for a story's rebase merge: its status, a file's lines and blocks, and a block action of say, restore, or approve. Use the method names and answers that S-1027's ADR (T-4357) and T-4359 give.
- `GET /api/merge/[id]` answers the story's merge, or none while no merge is open. It also says whether the host action that gates the writes is on, read from `project.info`'s `host_actions` as `GET /api/upgrade` reads `template-upgrade`.
- `GET /api/merge/[id]/file?path=` answers one file.
- `POST /api/merge/[id]/block` posts `{ path, block, action, text? }` and answers the file and the status after the write.
- Pass on flai's refusals as the upgrade routes do: 403 for the host action off, flai's words for a refusal, and 501 for a host flai too old to know the methods.
- `flaiover/src/lib/merge.ts` holds the page's pure model: flai's answers as types, reusing `lib/upgrade.ts`'s types for files, lines, and blocks where they match.
- This task waits for no other: it adds new files and new methods only.

## Done when

- `merge.test.ts` under `routes/api/merge` shows each route's answer, a merge that is not open, 403, a refusal, and 501.
- `lib/merge.test.ts` covers the model.
- `flai test` on the changed paths passes.

## Notes
