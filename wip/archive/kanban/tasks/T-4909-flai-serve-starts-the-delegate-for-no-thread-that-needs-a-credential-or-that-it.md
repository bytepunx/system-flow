---
id: T-4909
type: task
nature: feature
title: flai serve starts the delegate for no thread that needs a credential or that it left, and starts the asking agent once an act is done
status: done
parent: S-1138
owner: alex
created: 2027-01-01T02:20:19Z
updated: 2027-01-01T14:36:32Z
transitions:
  - to: ready
    at: 2027-01-01T14:18:38Z
    by: system-flow
  - to: in-progress
    at: 2027-01-01T14:18:38Z
    by: system-flow
  - to: done
    at: 2027-01-01T14:36:32Z
    by: agent-S-1138
stream: S-1138
tags: [cli]
touches: [flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/serve/delegate.go, flai/internal/serve/delegate_test.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/thread_sendback_test.go, design/adrs/0436-a-resolve-that-ends-the-wait-for-an-act-the-delegate-s-decision-left-the.md, design/adrs/README.md, flai/internal/inbox/threadevents.go, flai/internal/inbox/threadevents_test.go, flai/internal/serve/role_events.go, flai/internal/threads/act_test.go, flai/internal/threads/decide.go, flai/internal/threads/leave.go, flai/internal/threads/leave_test.go, flai/internal/threads/owner.go]
after: [T-4906]
usage:
  source: log
  seconds: 1074
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 4454
      output: 30224
      cache_read: 3021810
      cache_write: 170348
      cost: 2.4466
---
# T-4909 flai serve starts the delegate for no thread that needs a credential or that it left, and starts the asking agent once an act is done

## Work

Have `flai serve` act on the marks, as ADR-0433 sections 2, 6, and 7 say. It waits for T-4906, since the delegate's look and the block on a waiting story both read the inbox to tell whether a thread awaits the operator.

**What starts the delegate.** T-4872 keeps the match of `awaits-delegate` in one place, so that this story adds fields and cases to it. It no longer holds for:

- a thread that needs a credential, marked by its opener or by the delegate;
- a thread the delegate left, while that leave stands;
- a decided thread whose act waits for the operator.

Each of these comes before every row of the ADR's table, a permission prompt included, and a later recommendation changes none of them.

**A class turned on** ends a leave for that class. The delegate's launcher takes a thread once since its newest entry, and the leave is that entry, so the schedule would pass the thread over for good. Have it take such a thread again, once: at the next look after the class is on, or at the first look of a `flai serve` started since. A class turned off and on again with no run between starts nothing twice. The manifest is read at each look.

**What the agent that asked waits for.** A leave starts nobody and sends no story back. A decision whose act waits starts nobody either, since nothing has changed for the agent, and the story's block `awaiting the operator on TH-nnnn` stays. The operator's next entry, or their resolve, starts the agent as any answer does. Its prompt names the thread, where it reads the decision and what the operator wrote. A story in review is sent back on the operator's entry, as it is today.

Say in the condition's line of help what it leaves out. Drop `agents_activity.go` or `thread_sendback.go` from the touches if the threads package's answers carry the case.

## Done when

- Tests start no run for each of the three kinds of thread, at once, after the wait, and when the schedule comes round, and none when the orchestrator recommends on one that was left.
- Tests leave a thread for a class, turn the class on, and find one run for it; with two classes off, none until both are on; and one run after a restart of `flai serve`.
- Tests find a run for a left thread on which an agent asked again after the operator's answer.
- Tests end a story's agent, a planner, and the orchestrator on a question and decide it with an act. They find nobody started and the story still blocked, and each started once when the operator writes, or resolves the thread without a word.
- Failure cases are covered: a manifest that cannot be read when the class is judged, which starts nothing and is logged once; a thread left during a run that took others; the host action turned off with a left thread; and a story in review whose thread is left, which stays in review.
- `flai test` passes on the paths, and `flai test race` passes, since this is concurrent code.

## Notes
