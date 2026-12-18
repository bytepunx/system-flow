---
id: T-4283
type: task
nature: improvement
title: flai accept --resolve and the agent image lookup read the workflow's roles, not the name review
status: done
parent: S-1011
owner: alex
created: 2026-12-18T00:13:01Z
updated: 2026-12-18T19:08:14Z
transitions:
  - to: ready
    at: 2026-12-18T18:23:00Z
    by: agent-S-1011
  - to: in-progress
    at: 2026-12-18T18:23:01Z
    by: agent-S-1011
  - to: done
    at: 2026-12-18T19:08:14Z
    by: agent-S-1011
stream: S-1011
tags: [cli]
touches: [flai/cmd/accept_resolve.go, flai/cmd/accept_resolve_test.go, flai/cmd/image.go, flai/cmd/image_test.go]
after: [T-4281]
usage:
  source: log
  seconds: 2713
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 328
      output: 18409
      cache_read: 3842076
      cache_write: 211582
      cost: 2.3537
  strategic:
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 5
          cache_read: 15718
          cache_write: 569
          cost: 0.006
---
# T-4283 flai accept --resolve and the agent image lookup read the workflow's roles, not the name review

## Work

- In `accept_resolve.go`, refuse a story whose status `repo.Flow().AwaitsAcceptance` does not give, in place of `it.Status != workitem.Review`. The reason names the state it is in and the state or states it needs, from `AcceptFrom`. On the baseline the words stay as they are. The MCP `resolve` runs `flai accept --resolve` on the host through its accepter, so this refusal is its refusal too.
- In `image.go`, `projectAgents` takes the stories in a state a story's agent may run in, through the helper T-4281 adds to `review.go`, in place of naming `ready`, `in-progress`, and `review`. On the fixture board a story in `validating` needs its image as one in `review` does.
- In `accept_resolve_test.go`, with T-4281's fixture board, show that `flai accept --resolve` refuses a story in `review` with a reason that names `validating`, and takes one in `validating`. In `image_test.go`, show the lookup on the fixture board and on the baseline.

It waits for T-4281, whose fixture board and helper its tests and `image.go` read. It shares no path with the other tasks of its layer, so it runs beside them.

## Done when

- No comparison with `workitem.Review` is left in the two files.
- The new tests pass, and every existing test of `flai/cmd` for `accept --resolve` and `image` passes unchanged on the baseline.
- `flai test` on the four files passes.

## Notes
