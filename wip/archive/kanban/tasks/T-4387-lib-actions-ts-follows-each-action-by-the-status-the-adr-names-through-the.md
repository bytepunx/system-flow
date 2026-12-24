---
id: T-4387
type: task
nature: feature
title: lib/actions.ts follows each action by the status the ADR names, through the WebSocket where an event exists and by polling otherwise
status: done
parent: S-1032
owner: alex
created: 2026-12-23T03:51:40Z
updated: 2026-12-24T06:44:46Z
transitions:
  - to: ready
    at: 2026-12-24T06:28:22Z
    by: agent-S-1032
  - to: in-progress
    at: 2026-12-24T06:28:23Z
    by: agent-S-1032
  - to: done
    at: 2026-12-24T06:44:46Z
    by: agent-S-1032
stream: S-1032
tags: [dashboard]
touches: [flaiover/src/lib/actions.ts, flaiover/src/lib/actions.test.ts, flaiover/src/lib/events.ts, flaiover/src/lib/events.test.ts]
usage:
  source: log
  seconds: 983
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 556
      output: 61281
      cache_read: 10664900
      cache_write: 299663
      cost: 5.1611
---
# T-4387 lib/actions.ts follows each action by the status the ADR names, through the WebSocket where an event exists and by polling otherwise

## Work

Criterion 2. It waits for nothing in this story. T-4386, beside it, makes the live-events socket send `{type: 'run', request_id, state}`; this task makes the browser hear it.

- `lib/events.ts`: `Listener` gains `run(request_id, state)`, decoded from the `run` message, with a test in `events.test.ts`.
- `lib/actions.ts`: the client types of an action as `threads.list` serves it (S-1031's `hostapi.ServedAction`: `method`, `params`, `label`, `follow {kind, story?}`, `confirm?`, `host_action`, `enabled`), and the run's state: running, passed, or failed with its reason and the refusal's own actions, and a link to where the run shows.
- A follower per kind criterion 2 names, plus `answer`: `resolve` (`resolve.status` through `/api/items/<id>/resolve`, as `Review.svelte` polls it, and the `resolve` event), `kluster` and `checks` (the ADR-0357 events through `listen`, and their reads), `image` (as `routes/ops/images/+page.svelte` reads the image job), `agent` (the agent's status, as the dots read it, and the `agent` event), `upgrade` (`lib/hostflai.svelte.ts`'s watch, until the connection is back with the version asked for), `queue` and `lane` (`board.get` on `change`), and `run` (the `run` event, with a poll of `GET /api/actions?request_id=` as the fallback). An event triggers a read; with no event, it polls.
- `run(action)`: makes a request ID with `crypto.randomUUID()`, starts the follower, and posts `{method, params, host_action, request_id}` to `/api/actions`. A refusal ends the run failed with its message and actions.

## Done when

- Tests in `actions.test.ts` cover each follower kind's states and the link it gives, with `$lib/events` and `$lib/api` mocked.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Widened by agent-S-1032 to the browser half of the `run` event.
