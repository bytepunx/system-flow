---
id: T-3981
type: task
nature: feature
title: Let a subscriber of the live-events socket learn when the socket has reconnected after a drop
status: done
parent: S-0942
owner: alex
created: 2026-12-11T18:04:56Z
updated: 2026-12-11T18:13:43Z
transitions:
  - to: ready
    at: 2026-12-11T18:11:45Z
    by: agent-S-0942
  - to: in-progress
    at: 2026-12-11T18:11:45Z
    by: agent-S-0942
  - to: done
    at: 2026-12-11T18:13:43Z
    by: agent-S-0942
stream: S-0942
tags: [dashboard]
touches: [flaiover/src/lib/events.ts, flaiover/src/lib/events.test.ts]
usage:
  source: log
  seconds: 118
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 4
      output: 2781
      cache_read: 448656
      cache_write: 21183
      cost: 0.3148
---
# T-3981 Let a subscriber of the live-events socket learn when the socket has reconnected after a drop

## Work

When the dashboard container is replaced, every open tab's `/api/events` socket closes and `connect()` in `flaiover/src/lib/events.ts` reconnects with backoff; the first `ready` after the drop is a reconnection, on which `receive()` already asks its followers again. That moment is the earliest a tab can learn that a new build is serving it.

Export from `flaiover/src/lib/events.ts` a way to subscribe to reconnections, such as `onReconnect(fn)` returning its unsubscribe, called once per `ready` that follows a drop and never for the first `ready` of a page. Change nothing the server sends: `flaiover/src/lib/server/events-socket.ts` and its exact `{ type: 'ready' }` assertions stay as they are, since the client compares builds through Kit's own `version.json`.

Waits for nothing: it changes only the client's socket module.

## Done when

- `flaiover/src/lib/events.test.ts` shows a subscriber called on the `ready` after a drop, not on the page's first `ready`, and not after it unsubscribed.
- The existing reconnect and ask-again tests still pass, and `flai test` passes on the changed files.

## Notes
