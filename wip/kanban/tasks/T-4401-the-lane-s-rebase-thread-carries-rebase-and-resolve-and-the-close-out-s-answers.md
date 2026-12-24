---
id: T-4401
type: task
nature: improvement
title: The lane's rebase thread carries Rebase and resolve, and the close-out's answers carry Start the story or Close out again
status: backlog
parent: S-1034
owner: alex
created: 2026-12-23T03:53:46Z
updated: 2026-12-23T03:53:46Z
transitions: []
stream: S-1034
tags: [cli]
touches: [flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go]
after: [T-4397]
---
# T-4401 The lane's rebase thread carries Rebase and resolve, and the close-out's answers carry Start the story or Close out again

## Work

Criteria 4 and 5. It waits for T-4397, whose constructors it uses.

- `runRebase` (`flai/internal/serve/statejob.go`, about line 477) and `threadText` (about line 845): `accept.resolve` for the story. S-1029 changes this file while it is in progress: sync first and keep its behaviour.
- `verifyPass.answer` (`flai/internal/serve/verifyjob.go`, about line 398) and `verifyPass.command` (about line 606): `story.start` or `verify.run` where the operator is meant to act. An answer the story's agent reads keeps its command. `flai stream open` keeps its words; its own story adds the method.

## Done when

- Tests in `statejob_test.go` and `verifyjob_test.go` find the actions, and the agent's commands still in its words.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
