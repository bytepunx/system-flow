---
id: T-3907
type: task
nature: feature
title: flai serve tells the dashboard when a story's kluster job or checks run starts and ends, and flaiover relays it to the browser, with tests
status: backlog
parent: S-0921
owner: alex
created: 2026-12-09T17:21:48Z
updated: 2026-12-09T17:21:48Z
transitions: []
stream: S-0921
tags: [flai, serve, flaiover]
touches: [flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/checks.go, flai/internal/serve/checks_test.go, design/system/flai-cli.md, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/server/events-socket.ts, flaiover/src/lib/server/events-socket.test.ts, flaiover/src/lib/events.ts, flaiover/src/lib/events.test.ts]
after: [T-3905]
---
# T-3907 flai serve tells the dashboard when a story's kluster job or checks run starts and ends, and flaiover relays it to the browser, with tests

## Work

Build the notification T-3905's ADR names; it waits for T-3905 because the notification's name and steps are that ADR's.

- In `flai/internal/serve/kluster_requests.go`, where a story's kluster job starts and where `announceKluster` reports its end, send the channel notification for the story with the job's kind and step, as `tellResolve` sends `resolve` (`flai/internal/serve/autoresolve.go`). Do the same in `flai/internal/serve/checks.go` when a story's checks run starts and when it ends.
- Test each send in `flai/internal/serve/kluster_requests_test.go` and `flai/internal/serve/checks_test.go`, capturing the notification as `autoresolve_test.go` captures `ResolveChanged`: one at the start, one at the end, none for a refused request.
- In flaiover, relay it from the agent channel (`flaiover/src/lib/server/agent.ts`) onto the live-events socket as a new arm of the message union in `flaiover/src/lib/server/events-socket.ts`, and add a `Listener` entry for it in `flaiover/src/lib/events.ts`, with tests beside each.
- Describe the notification under `design/system/flai-cli.md`'s paragraph that lists the channel's notifications, in a sentence of its own, with the ADR's link.

## Done when

- A story's kluster job and checks run each send the notification at start and at end, a browser listening on the live-events socket receives it with the story, kind, and step, and the tests show both sides.

## Notes

S-0910 adds the `resolve` step `state` in `flai/internal/serve/autoresolve.go`, `flaiover/src/lib/events.ts`, and `flaiover/src/lib/server/agent.ts`; sync first and add beside it.
