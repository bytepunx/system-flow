---
id: T-4922
type: task
nature: feature
title: An overrule sends a story in review or the validating lane back with the operator's words, starts the agent again, and stops a write that was allowed
status: done
parent: S-1140
owner: alex
created: 2027-01-01T02:36:27Z
updated: 2027-01-02T03:05:07Z
transitions:
  - to: ready
    at: 2027-01-02T01:55:06Z
    by: agent-S-1140
  - to: in-progress
    at: 2027-01-02T01:55:06Z
    by: agent-S-1140
  - to: done
    at: 2027-01-02T03:05:07Z
    by: agent-S-1140
stream: S-1140
tags: [cli]
touches: [flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/serve/thread_sendback.go, flai/internal/serve/thread_sendback_test.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/replan_test.go, flai/internal/ask/ask.go, flai/internal/ask/ask_test.go, flai/internal/serve/lane_land.go]
after: [T-4921]
usage:
  source: log
  seconds: 4201
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 599
      output: 63958
      cache_read: 5625627
      cache_write: 715149
      cost: 6.2581
---
# T-4922 An overrule sends a story in review or the validating lane back with the operator's words, starts the agent again, and stops a write that was allowed

## Work

Have the work follow the overrule. Most of it happens today on the operator's reply on an open thread, and the overrule is one. It waits for T-4921, which reopens the thread and says what an overrule is.

- **The send back.** `flai serve` sends a story in review or in the validating lane back to `in-progress`. Its reason says that the operator overruled the delegate's decision on the thread, and quotes the first words of the answer and not of flai's own paragraphs. The reason must still be read back as a send back on that thread, and count in the rework figures as one by hand.
- **The agent.** The agent that asked had its answer, and has often resolved the thread and gone on since. So prove that a reopened thread starts it again: a story's agent that ended, once for each overrule, and a planner on a story that is not started. An agent that runs finds the thread in its inbox. Change the source only where a reply after a resolve is not found.
- **A write that was allowed.** An agent makes a held write again, and flai finds the thread of the same request and reads the answer there. After an overruled allow, that write is refused, with the operator's answer as the reason. After an overruled deny, it goes through when the answer begins with `allow`, as any answer of the operator's there.

A story that is blocked by hand is not sent back, and flai says so on the thread, as today.

## Done when

- Tests overrule a decision on a story in review and on one in the validating lane, on a thread that was resolved. They find the story in `in-progress` once, with the reason, and its agent started once. A second look does nothing more.
- Tests overrule on a story in progress whose agent ended, and find it started once. They overrule on a planner's thread on a story in the backlog, and find the planner started.
- The rework figures count such a send back as they count the operator's reply.
- Tests make the same write again after an overruled allow and find it refused, and after an overruled deny, with an answer that allows and one that does not.
- Failure cases are covered: an overrule while the agent runs, which starts nobody; a story blocked by hand; a send back the workflow refuses, said on the thread once; a story whose landing began before the overrule, which does not land while the thread is open; and a cancelled and a done story, which start nothing.
- `flai test` passes on the paths, and `flai test race` passes, since this is concurrent code.

## Notes
