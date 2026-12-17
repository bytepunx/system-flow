---
id: T-4174
type: task
nature: remediation
title: The dashboard's hub names an assistant turn's agent event assistant, so the assistant's page reads its runs again
status: done
parent: S-0991
owner: alex
created: 2026-12-17T08:31:47Z
updated: 2026-12-17T09:55:50Z
transitions:
  - to: ready
    at: 2026-12-17T09:43:28Z
    by: agent-S-0991
  - to: in-progress
    at: 2026-12-17T09:43:29Z
    by: agent-S-0991
  - to: done
    at: 2026-12-17T09:55:50Z
    by: agent-S-0991
stream: S-0991
tags: [dashboard]
touches: [flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/roles.test.ts]
usage:
  source: log
  seconds: 741
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 13
      output: 1802
      cache_read: 1295295
      cache_write: 27258
      cost: 0.4872
---
# T-4174 The dashboard's hub names an assistant turn's agent event assistant, so the assistant's page reads its runs again

## Work

The hub in `flaiover/src/lib/server/agent.ts` turns flai serve's `agent` notification into an id: the story, the item, `ORCHESTRATOR`, `ANALYZER`, or `CURATOR` for the roles `orchestrate`, `analyze`, and `curate`, or a defined role's name. An assistant turn's notification names none of them today, so its id is empty and the hub drops it (I-0472). The assistant's page, `flaiover/src/routes/workflow/assistant/+page.svelte`, reads its runs again only when `concernsRole(view.role, id)` holds, which compares the id with the role's name, `assistant`.

Once flai serve sends `{project, role: 'assist'}` for a turn, as T-4173 makes it, the hub must name it `assistant`:

- Export `ASSISTANT = 'assistant'` beside `CURATOR`, and map `role: 'assist'` to it in the `agent` branch of the hub's message handler. Keep the comments on the hub and the branch true.
- Add a case to `flaiover/src/lib/server/agent.test.ts` beside the curator's `role: 'curate'` one: the notification `{ project, role: 'assist' }` emits `agent` with `assistant`.
- Add a case to `flaiover/src/lib/roles.test.ts` that `concernsRole` holds for the assistant's role and the id `assistant`, and not for `assist`.

The page needs no change. A flai older than T-4173 sends no role for a turn, and the hub drops it as before.

It waits for no task: the notification's shape, `role: assist`, is fixed in the story's Notes, so it runs beside T-4173 and shares no file with it.

## Done when

- The hub emits `agent` with `assistant` for the notification `{ project, role: 'assist' }`, and the new test fails without the mapping.
- The `concernsRole` case passes for `assistant` and fails for `assist`.
- `flai test` passes on the three files.

## Notes
