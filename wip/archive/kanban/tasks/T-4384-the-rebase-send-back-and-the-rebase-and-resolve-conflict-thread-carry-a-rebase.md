---
id: T-4384
type: task
nature: feature
title: The rebase send-back and the rebase-and-resolve conflict thread carry a Rebase and resolve action, and their operator words name no command
status: done
parent: S-1031
owner: alex
created: 2026-12-23T03:50:39Z
updated: 2026-12-24T05:42:23Z
transitions:
  - to: ready
    at: 2026-12-24T05:14:48Z
    by: agent-S-1031
  - to: in-progress
    at: 2026-12-24T05:14:50Z
    by: agent-S-1031
  - to: done
    at: 2026-12-24T05:42:23Z
    by: agent-S-1031
stream: S-1031
tags: [cli]
touches: [flai/cmd/accept.go, flai/cmd/accept_merger.go, flai/cmd/accept_conflict_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go]
after: [T-4381]
usage:
  source: log
  seconds: 1653
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 586
      output: 16870
      cache_read: 4194017
      cache_write: 129696
      cost: 1.9794
---
# T-4384 The rebase send-back and the rebase-and-resolve conflict thread carry a Rebase and resolve action, and their operator words name no command

## Work

Criterion 5. It waits for T-4381, since the threads it writes take actions through `NewOptions.Actions` (for `NewByFlai`) and `Marks.Actions` (for `ReplyWith`).

- `sentBackText` and `openSentBack` (`flai/cmd/accept.go`), through `sendback.Thread` (`flai/internal/sendback/sendback.go`): the thread carries `actions.RebaseAndResolve(story)`, that is `accept.resolve` for the story, labelled **Rebase and resolve**, followed by `resolve.status`.
- `conflictText`, `mergerText`, and `stepText` (`flai/internal/serve/resolvejob.go`): the same action on the thread they write.
- Split the words as ADR-0402 decides: the operator's words describe what happened and name no command to type; the agent's words still name `git add`, `flai stream sync`, and `git rebase --abort`, and refer to the operator's step by its label.
- No `agent.restart` action: these texts never tell the operator to start the agent again.
- S-1029, in review, changes these files too. Keep its behaviour.

## Done when

- Tests in `accept_conflict_test.go`, `resolvejob_test.go`, and `sendback_test.go` find the action on the thread, and the agent's commands still in its words.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Revised by agent-S-1031: `sendback.Thread` joins the touches, and `agent.restart` is dropped.
