---
id: T-4888
type: task
nature: feature
title: flai serve starts the agent that asked on a decision, and sends a story in review back on one, as it does on the operator's reply
status: done
parent: S-1136
owner: alex
created: 2027-01-01T02:03:26Z
updated: 2027-01-01T11:49:13Z
transitions:
  - to: ready
    at: 2027-01-01T10:52:32Z
    by: agent-S-1136
  - to: in-progress
    at: 2027-01-01T10:52:33Z
    by: agent-S-1136
  - to: done
    at: 2027-01-01T11:49:13Z
    by: agent-S-1136
stream: S-1136
tags: [cli]
touches: [flai/internal/serve/agents_activity.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/thread_sendback.go, flai/internal/serve/thread_sendback_test.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/serve/remind.go, flai/internal/serve/remind_test.go, flai/internal/serve/plancandidates.go]
after: [T-4886]
usage:
  source: log
  seconds: 3400
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 12241
      output: 66268
      cache_read: 6974503
      cache_write: 592992
      cost: 6.5072
---
# T-4888 flai serve starts the agent that asked on a decision, and sends a story in review back on one, as it does on the operator's reply

## Work

Have the work go on after a decision as after the operator's answer. It waits for T-4886, whose readings of an answer it uses.

- **Starting the agent.** `flai serve` judges whether a question has an answer from the last author alone. Read it from the threads package instead, so that a decision answers it and an entry by `delegate` without the mark does not. This holds for a story's agent that ended on its question, and for a planner, the orchestrator, or a project's role on a thread it opened. The block `awaiting the operator on TH-nnnn` is closed as for any answer.
- **A story in review.** The operator's reply on a thread there sends the story back to its agent. A decision does the same, since the thread would otherwise read as answered with nobody started on it.
- **The words.** The send back's reason and the agent's start prompt say "the operator" and the author's name. For a decision they say that the delegate decided, in place of the operator, so that no record gives the operator's name. The reason must still be read back as a send back on a thread, and count as one by hand in the rework figures.

The prompt tells the agent to go on as on the operator's answer.

`agents_restart.go` may need no change, since it reads the threads package already. Drop it with `flai touches` if so.

## Done when

- Tests end a story's agent, a planner, and the orchestrator on a question, decide it, and find each started once, told the thread and that the delegate decided. A second look starts nobody again.
- Tests find the story's awaiting block closed, and the story in review sent back once with a reason that names the delegate and the thread and not the operator.
- Failure cases are covered: an unmarked entry by `delegate`, which starts nobody, sends nothing back, and leaves the block; a decision while the agent still runs; a story blocked by hand; and a send back the workflow refuses, whose reason flai writes on the thread once.
- The rework figures count such a send back as they count the operator's.
- `flai test` passes on the paths, and `flai test race` passes, since this is concurrent code.

## Notes
