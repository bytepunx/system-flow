---
id: T-4876
type: task
nature: feature
title: flai serve starts the delegate for the threads that await the operator, one run for all of them, and on its schedule for those it missed
status: done
parent: S-1134
owner: alex
created: 2027-01-01T01:49:24Z
updated: 2027-01-01T03:47:47Z
transitions:
  - to: ready
    at: 2027-01-01T02:44:21Z
    by: system-flow
  - to: in-progress
    at: 2027-01-01T02:44:21Z
    by: system-flow
  - to: done
    at: 2027-01-01T03:47:47Z
    by: system-flow
stream: S-1134
tags: [cli]
touches: [flai/internal/serve/delegate.go, flai/internal/serve/delegate_test.go, flai/internal/serve/serve.go, flai/internal/serve/agents.go, flai/internal/serve/role.go, flai/internal/serve/refused_thread.go, flai/internal/harness/harness.go, flai/internal/harness/adapters.go, flai/internal/harness/harness_test.go, flai/cmd/serve_agent.go, flai/cmd/serve_view.go, flai/cmd/serve_actions_test.go]
after: [T-4874]
usage:
  source: log
  seconds: 3806
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 2059
      output: 85408
      cache_read: 8272011
      cache_write: 750326
      cost: 7.6238
---
# T-4876 flai serve starts the delegate for the threads that await the operator, one run for all of them, and on its schedule for those it missed

## Work

Give the delegate a launcher of its own in `flai/internal/serve/delegate.go`, as ADR-0433 section 2 says. It waits for T-4874, which ships the role file, the host action, and the condition's entry in the trigger.

At each look, while the `delegate` host action is on:

- Read the project's open threads, as the reminder reads those that await the operator, and judge each by the role file's `trigger`, with `awaits-delegate`. The orchestrator may answer threads when its host action is on and `answer_threads` is not `off`.
- Queue each thread the condition holds for as a reason, once for each newest entry. Wake the loop again when the first of the others comes due.
- Let a queued thread go when the operator answers it or it is resolved. Read each again just before the start.
- Start one run for every reason queued, `orchestration.coalesce` after the first, and none while a run goes. Those that come meanwhile wait for the next.
- When `roles.delegate.schedule` comes round, queue each thread the condition holds for that no run has taken since its newest entry. With none, start nothing. Without that rule the role would run every hour on the same threads, since it cannot decide one yet.
- A run that starts and then fails, on a failed exit or the usage limit, has taken none of its threads. Give them all back, as `settle` does with the orchestrator's reasons. The next run takes those the condition still holds for, whether a new thread or the schedule starts it. Threads given back start no run by themselves, so a delegate that keeps failing is tried again when the schedule comes round, and not at once.

Start the run as the merger's is started, from the role file or the baseline, with `roles.delegate.agent` over the project's agent, and give it its reasons: `roleRunFor` passes a built-in role none today, and the harness refuses them for any role but the orchestrator. Keep the queue in a file of its own under `flai serve`'s state folder, because `role-reasons.json` drops a role no project defines.

A start that is refused or fails writes nothing on a thread, so the threads stay with the operator. flai logs it, tells the operator of an agent that cannot start as it does for every role, and the schedule takes the threads again. A start the budget holds keeps the queue.

Turning the action off empties the queue. Turning it on takes the threads that await the operator then. A run asked for by hand is refused with words that name the host action. The Agents page's view gives the delegate's agent its host action.

`kinds.go` and `role_events.go` are in the story's touches and may need no change. Drop them with `flai touches` if so.

## Done when

- Tests start a run for each row of the ADR's table, at once or after the wait, and none for any other thread; with the orchestrator's action off, and with `answer_threads` `off`.
- A test queues two threads and a third while the run goes, and finds one run for the first two and one for the third, each told its reasons.
- A test starts `flai serve` with a thread missed while it was down, and finds the schedule takes it once: after a run that ends well, the next round starts nothing for it until it has a new entry.
- Tests fail a run after it started, once on its exit and once on the usage limit, with no new entry on its threads. They find that the threads start no run by themselves, that the schedule takes them again, that a run a new thread starts takes them too, and that one the operator answered meanwhile is let go.
- Failure cases are covered: the operator answers between the queue and the start; the host action off, and turned off with threads queued; the agent off in the manifest; a harness that does not resolve; a start that fails; a run that ends having logged nothing; a budget hold; a role file with no thread entry in its `trigger`; and a queue file that does not read.
- After a start or a run that fails, the thread's file is unchanged and it still awaits the operator.
- `flai test` passes on the paths, and `flai test race` passes, since this is concurrent code.

## Notes
