---
id: T-4513
type: task
nature: improvement
title: flai serve sends a story in review or validate back to in-progress on the operator's reply on a thread on it
status: done
parent: S-1061
owner: alex
created: 2026-12-24T17:17:58Z
updated: 2026-12-28T20:42:31Z
transitions:
  - to: ready
    at: 2026-12-28T20:03:31Z
    by: agent-S-1061
  - to: in-progress
    at: 2026-12-28T20:03:31Z
    by: agent-S-1061
  - to: done
    at: 2026-12-28T20:42:31Z
    by: agent-S-1061
stream: S-1061
tags: [cli]
touches: [flai/internal/serve/thread_sendback.go, flai/internal/serve/thread_sendback_test.go, flai/internal/serve/agents_launch.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go]
after: [T-4511]
usage:
  source: log
  seconds: 2340
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 547
      output: 39521
      cache_read: 7151714
      cache_write: 432806
      cost: 4.6989
---
# T-4513 flai serve sends a story in review or validate back to in-progress on the operator's reply on a thread on it

## Work

Criteria 1 and 3. It waits for T-4511, whose helper tells it which reply to act on.

- Add a pass in a new `flai/internal/serve/thread_sendback.go` that, for each story in a state of the waiting kind that is not the last (review and validate here), takes the operator's reply T-4511 finds. It moves the story to the workflow's send-back target (`sendback.Target`) as flai, with a reason that names the thread and quotes the reply's first line.
- Give the reason a builder of its own in `flai/internal/sendback/sendback.go`, beside `ByHandText`.
- Call the pass from `look` in `agents_launch.go`, before `startSentBack`.
- A send-back the workflow refuses, such as a blocked story, moves nothing. flai writes once on the thread why it could not send the story back, and the thread stays open.
- A resolve, a waiver, an acceptance, and a reply on a story in another state move nothing.

## Done when

- Tests in `thread_sendback_test.go` cover the success path: a reply on a story in review, and one in validate, each send the story back with the reason. They also cover the failure paths:
  - a resolve alone moves nothing
  - a waiver moves nothing
  - a reply on a story in progress moves nothing
  - a blocked story is not moved, and the thread says why
  - a second look at the same reply does nothing more
- `sendback_test.go` covers the reason's text.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
