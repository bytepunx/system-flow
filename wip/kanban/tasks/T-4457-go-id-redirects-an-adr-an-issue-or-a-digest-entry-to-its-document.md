---
id: T-4457
type: task
nature: improvement
title: "/go/<id> redirects an ADR, an issue, or a digest entry to its document"
status: backlog
parent: S-1048
owner: alex
created: 2026-12-23T05:54:54Z
updated: 2026-12-23T05:54:54Z
transitions: []
stream: S-1048
tags: [dashboard]
touches: ["flaiover/src/routes/go/[id]/+server.ts", "flaiover/src/routes/go/[id]/go.test.ts"]
after: [T-4456]
---
# T-4457 /go/<id> redirects an ADR, an issue, or a digest entry to its document

## Work

Criteria 2 and 6, the route half. It waits for T-4456, whose pattern tells the route an ID's kind.

- An ADR through `adrs.list`, as `adrs()` in `lib/server/search.ts` reads it, an issue through `issue.list`, and a digest entry through `docs.tree`, matching `design/digest/D-nnnn-*.md`.
- A redirect to `/docs/<path>`, keeping the request's `?project=`.
- 404 with a message that names the ID when it is malformed or nothing matches. An epic, story, task, thread, or conversation ID redirects to its own href, so a hand-typed `/go/<id>` works for every kind.

## Done when

- Route tests cover each document kind, an epic ID, an unknown ID, a malformed ID, and the project parameter.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.
