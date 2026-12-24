---
id: T-4401
type: task
nature: improvement
title: The lane's rebase thread carries Rebase and resolve, and the close-out's answers carry Start the story or Close out again
status: done
parent: S-1034
owner: alex
created: 2026-12-23T03:53:46Z
updated: 2026-12-24T17:38:18Z
transitions:
  - to: ready
    at: 2026-12-24T16:55:00Z
    by: agent-S-1034
  - to: in-progress
    at: 2026-12-24T16:55:00Z
    by: agent-S-1034
  - to: done
    at: 2026-12-24T17:38:18Z
    by: agent-S-1034
stream: S-1034
tags: [cli]
touches: [flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go]
after: [T-4397]
usage:
  source: log
  seconds: 2598
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 336
      output: 17728
      cache_read: 4721210
      cache_write: 168926
      cost: 2.2719
---
# T-4401 The lane's rebase thread carries Rebase and resolve, and the close-out's answers carry Start the story or Close out again

## Work

Criteria 4, 5, and 6. It waits for T-4397, whose constructors it uses.

- `runRebase` (`flai/internal/serve/statejob.go`, about line 477) and `threadText` (about line 845, row A5): `accept.resolve` for the story. The agent's commands in A5 keep their words. `settle` (A6): words that say what happened, with `thread.new` and `item.move` left as words where no constructor fits. S-1029 changes this file while it is in progress: keep its behaviour.
- `verifyPass.answer` (`flai/internal/serve/verifyjob.go`, about line 398): `story.start` where the operator is meant to act; `host.upgrade` where the job's kind is unknown (B55). `verifyPass.command` (about line 606, B57): `verify.run` for the operator in place of `flai verify --record-issues`. An answer the story's agent reads keeps its command. `flai stream open` (B56, B60) keeps its words; S-1043 adds the method.

## Done when

- Tests in `statejob_test.go` and `verifyjob_test.go` find the actions, and the agent's commands still in its words.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Widened by agent-S-1034 to rows B55 and B57.
