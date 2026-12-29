---
id: T-4597
type: task
nature: remediation
title: The send-back of a Rebase and resolve job and of the validating lane's job says why the story's agent cannot be started, with its action
status: done
parent: S-1073
owner: alex
created: 2026-12-28T23:48:59Z
updated: 2026-12-29T22:44:56Z
transitions:
  - to: ready
    at: 2026-12-29T22:28:07Z
    by: system-flow
  - to: in-progress
    at: 2026-12-29T22:28:07Z
    by: system-flow
  - to: done
    at: 2026-12-29T22:44:56Z
    by: agent-S-1073
stream: S-1073
tags: [cli]
touches: [flai/internal/serve/resolvejob.go, flai/internal/serve/statejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob_test.go]
after: [T-4596]
usage:
  source: log
  seconds: 1009
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 271
      output: 9440
      cache_read: 2091276
      cache_write: 92759
      cost: 1.3502
---
# T-4597 The send-back of a Rebase and resolve job and of the validating lane's job says why the story's agent cannot be started, with its action

## Work

`branchRebase.handToAgent` writes why the story's agent cannot be started only in the job's log. The job then sends the story back on a thread for that agent. `startAcceptSentBack` does not start it while the agent host action is off or the operator stopped its last run, and the thread does not say so.

- `handToAgent` keeps the error on the `branchRebase` when the agent cannot be started. It still writes the words in the job's log.
- Write one exported function in `resolvejob.go` that gives, for a story and that error, the sentence for the thread, saying that flai serve cannot start the story's agent on it and why, and the actions the error carries, read with `carriedActions`. For a nil error it gives neither. T-4598 uses it for `flai accept --lane`.
- The Rebase and resolve job's send-back over conflicts (`settle`, `conflictText`, `sendBack`) adds the sentence and gives the thread the actions, before **Rebase and resolve**.
- The state job's send-back out of the validating lane (`threadText`, `sendBackActions`) does the same.
- A send-back for another reason, one of a job with `noAgent`, and a rebase the merger or the agent took keep their words and their actions.

It waits for T-4596: it reads the error that task writes, and both change `flai/internal/serve`.

## Done when

- `TestAgentFallbackSendsTheStoryBackWhileItsAgentCannotBeStarted` finds the reason on the send-back's thread, **Turn on agent** first, and **Rebase and resolve** after it. The same holds for a stopped agent with **Restart the agent**.
- `TestALaneEntryRebaseNeitherCanTakeSendsTheStoryBack` finds the same on the lane's thread.
- An error with no action, such as `agent.enabled` false, adds its words and leaves **Rebase and resolve** as the only action.
- A send-back whose close-out failed, and one of a state job outside the lane, have the words and actions they have today.
- A send-back written on a thread still open from an earlier one carries the actions on its new entry.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1073.
