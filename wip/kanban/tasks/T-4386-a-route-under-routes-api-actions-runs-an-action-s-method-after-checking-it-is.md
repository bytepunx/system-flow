---
id: T-4386
type: task
nature: feature
title: A route under routes/api/actions runs an action's method after checking it is offered and its host action is on, and serves the run record
status: backlog
parent: S-1032
owner: alex
created: 2026-12-23T03:51:35Z
updated: 2026-12-23T03:51:35Z
transitions: []
stream: S-1032
tags: [dashboard]
touches: [flaiover/src/routes/api/actions/+server.ts, flaiover/src/routes/api/actions/actions.test.ts, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts]
---
# T-4386 A route under routes/api/actions runs an action's method after checking it is offered and its host action is on, and serves the run record

## Work

Criterion 1. It waits for nothing in this story; the story waits for S-1031's run record read.

- POST runs an action: check the method against the host's write methods and the project's `host_actions` (`lib/server/repo.ts`, `Manifest.host_actions`), then call `Repo.write` (`lib/server/repo.ts`, about line 932) with the action's parameters. Return a refusal with `respond()` (`lib/server/respond.ts`), keeping its data.
- GET serves S-1031's run record read for an action with no status of its own.
- Add the read method to `REQUIRED_METHODS` (`lib/server/agent.ts`), as D-0612 says a new host method needs, and its test in `agent.test.ts`.

## Done when

- Tests in `actions.test.ts` cover a run, a method not offered, a host action off, a refusal passed through, and a read of a run record.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
