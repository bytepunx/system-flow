---
id: T-4386
type: task
nature: feature
title: A route under routes/api/actions runs an action's method after checking it is offered and its host action is on, and serves the run record
status: done
parent: S-1032
owner: alex
created: 2026-12-23T03:51:35Z
updated: 2026-12-24T06:44:25Z
transitions:
  - to: ready
    at: 2026-12-24T06:28:22Z
    by: agent-S-1032
  - to: in-progress
    at: 2026-12-24T06:28:22Z
    by: agent-S-1032
  - to: done
    at: 2026-12-24T06:44:25Z
    by: agent-S-1032
stream: S-1032
tags: [dashboard]
touches: [flaiover/src/routes/api/actions/+server.ts, flaiover/src/routes/api/actions/actions.test.ts, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/server/repo.ts, flaiover/src/lib/server/project-events.test.ts, flaiover/src/lib/server/events-socket.ts, flaiover/src/lib/server/events-socket.test.ts]
usage:
  source: log
  seconds: 963
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 533
      output: 58741
      cache_read: 10222805
      cache_write: 287241
      cost: 4.9471
---
# T-4386 A route under routes/api/actions runs an action's method after checking it is offered and its host action is on, and serves the run record

## Work

Criterion 1, and the server half of criterion 2's run-record event. It waits for nothing in this story; the story waits for S-1031's `run.status` and `run` notification (flai 1.136.0).

- POST `/api/actions` takes `{method, params, host_action?, request_id}`. `request_id` is the browser's own UUID, so the page can follow the run while the write is still running. Refuse (400) a method the connected flai does not offer as a write (the hub's methods from `hello`; ADR-0402 § 1), and (403, with `{action, actions}` naming the **Turn on** action) a `host_action` the project's `host_actions` does not have on. Then call `Repo.write` with the params and that request ID: give `Repo.write` (`lib/server/repo.ts`) an optional `request_id` in its options, used in place of `randomUUID()` when given. Return a refusal with `respond()` (`lib/server/respond.ts`), keeping its data, the refusal's own `actions` included. Return `{request_id, data}` on success.
- GET `/api/actions?request_id=…` serves `run.status`.
- Relay flai serve's `run` notification (`{project, request_id, state}`) to the browser as D-0731 says: `AgentHub.settle()` in `lib/server/agent.ts` emits `run`, the registry passes it on with the project key, `Repo.watch()` in `repo.ts` re-emits it (no board cache to drop), and `events-socket.ts` sends `{type: 'run', request_id, state}`. Tests in `agent.test.ts`, `project-events.test.ts`, and `events-socket.test.ts`. The browser's `lib/events.ts` side is T-4387's.
- `run.status` is in `REQUIRED_METHODS` already; add its release, flai 1.136.0, to `METHOD_RELEASES`.

## Done when

- Tests in `actions.test.ts` cover a run, a method not offered, a host action off, a refusal passed through with its data, the request ID passed to the write, and a read of a run record.
- The `run` relay has its tests at each hop.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Widened by agent-S-1032: the `run` relay and the browser's request ID (see the narrative's Decisions).
