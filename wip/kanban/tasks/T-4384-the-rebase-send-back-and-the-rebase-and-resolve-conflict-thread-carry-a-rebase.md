---
id: T-4384
type: task
nature: feature
title: The rebase send-back and the rebase-and-resolve conflict thread carry a Rebase and resolve action, and their operator words name no command
status: backlog
parent: S-1031
owner: alex
created: 2026-12-23T03:50:39Z
updated: 2026-12-23T03:50:39Z
transitions: []
stream: S-1031
tags: [cli]
touches: [flai/cmd/accept.go, flai/cmd/accept_conflict_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go]
after: [T-4381]
---
# T-4384 The rebase send-back and the rebase-and-resolve conflict thread carry a Rebase and resolve action, and their operator words name no command

## Work

Criterion 5. It waits for T-4381, since the threads it writes take actions through `NewByFlai`, `OpenByFlai`, and `ReplyWith`.

- `sentBackText` and `openSentBack` (`flai/cmd/accept.go`, about lines 1066–1105): the thread carries `accept.resolve` for the story, labelled **Rebase and resolve**, followed by `resolve.status`.
- `conflictText`, `mergerText`, and `stepText` (`flai/internal/serve/resolvejob.go`, about lines 544–622): the same action, and `agent.restart` where the text tells the operator to start the agent again.
- Split the words as the ADR decides: the operator's words describe what happened; the agent's still name `git add`, `flai stream sync`, and `git rebase --abort`.
- S-1029 changes these files too, while it is in progress. Sync before you start, and keep its behaviour.

## Done when

- Tests in `accept_conflict_test.go` and `resolvejob_test.go` find the action on the thread, and the agent's commands still in its words.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
