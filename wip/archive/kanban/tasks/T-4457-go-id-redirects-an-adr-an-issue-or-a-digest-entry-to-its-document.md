---
id: T-4457
type: task
nature: improvement
title: "/go/<id> redirects an ADR, an issue, or a digest entry to its document"
status: done
parent: S-1048
owner: alex
created: 2026-12-23T05:54:54Z
updated: 2026-12-30T06:29:41Z
transitions:
  - to: ready
    at: 2026-12-30T06:24:43Z
    by: agent-S-1048
  - to: in-progress
    at: 2026-12-30T06:24:44Z
    by: agent-S-1048
  - to: done
    at: 2026-12-30T06:29:41Z
    by: agent-S-1048
stream: S-1048
tags: [dashboard]
touches: ["flaiover/src/routes/go/[id]/+server.ts", "flaiover/src/routes/go/[id]/go.test.ts", flaiover/src/lib/idlinks.ts]
after: [T-4456]
usage:
  source: log
  seconds: 297
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 189
      output: 9676
      cache_read: 2610574
      cache_write: 65382
      cost: 1.1659
  strategic:
    - kind: orchestrator
      seconds: 22
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 26
          cache_read: 92926
          cache_write: 2268
          cost: 0.1205
---
# T-4457 /go/<id> redirects an ADR, an issue, or a digest entry to its document

## Work

Criteria 2 and 6, the route half. It waits for T-4456, whose pattern tells the route an ID's kind.

- An ADR through `adrs.list`, as `adrs()` in `lib/server/search.ts` reads it, an issue through `issue.list`, and a digest entry through `docs.tree`, matching `design/digest/D-nnnn-*.md`.
- A redirect to `/docs/<path>`, keeping the request's `?project=`.
- 404 with a message that names the ID when it is malformed or nothing matches. An epic, story, task, thread, or conversation ID redirects to its own href, so a hand-typed `/go/<id>` works for every kind.

## Done when

- Route tests cover each document kind, an epic ID, an unknown ID, a malformed ID, and the project parameter.
- A route test covers a host read that fails, such as with no flai connected or on a timeout: the route answers with that error's own status and message, not 404.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.

Added by planner-S-1048 on 2026-12-29:

- `projectHref` in `lib/projectlinks.ts` keeps `?project=`, as `routes/charts/+page.ts` does in its redirect. It puts the query before a hash, which a conversation's `/messages#<id>` needs.
- A host read that fails throws `RepoError` or `AgentError` with its own status, as `lib/server/respond.ts` maps them. Answer with that status and message, not with 404, which would say the ID does not exist. The second item of Done when was approved on TH-1729.
- `issue.list` leaves out an issue recorded only on an open story's branch, so that ID answers 404 until the story is accepted.
