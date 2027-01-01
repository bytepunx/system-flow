---
id: T-4887
type: task
nature: feature
title: The inboxes, the orchestrator's pack, and the digest take a decided thread as answered and no longer awaiting the operator
status: done
parent: S-1136
owner: alex
created: 2027-01-01T02:03:18Z
updated: 2027-01-01T11:48:54Z
transitions:
  - to: ready
    at: 2027-01-01T10:52:32Z
    by: agent-S-1136
  - to: in-progress
    at: 2027-01-01T10:52:32Z
    by: agent-S-1136
  - to: done
    at: 2027-01-01T11:48:54Z
    by: agent-S-1136
stream: S-1136
tags: [cli]
touches: [flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flai/internal/inbox/threadevents.go, flai/internal/inbox/threadevents_test.go, flai/internal/context/strategic.go, flai/internal/context/strategic_test.go, flai/internal/hostapi/people.go, flai/internal/hostapi/people_test.go, flai/internal/digest/answer.go, flai/internal/digest/answer_test.go, flai/internal/threads/decide.go, flai/internal/threads/decide_test.go, flai/internal/threads/threads.go, flai/internal/threads/answered.go, flai/internal/threads/owner.go]
after: [T-4886]
usage:
  source: log
  seconds: 3382
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 4431
      output: 23986
      cache_read: 2524507
      cache_write: 214641
      cost: 2.3554
---
# T-4887 The inboxes, the orchestrator's pack, and the digest take a decided thread as answered and no longer awaiting the operator

## Work

Four places outside the threads package work out whom a thread awaits, or what answered it, from the last author's name. Each would still show a decided thread as waiting for the operator, since `delegate` is none of the operator's names. It waits for T-4886, whose reading of a decision each one asks.

- **The agents' inbox**, `inbox.Summarize`: a thread whose newest entry is a decision awaits the agent that takes part in it, and nobody else. The `thread` event tells that agent, and the orchestrator is told of none that await the operator. The reminders of `flai serve` follow from this.
- **The orchestrator's pack**, `awaitingOperator` in `strategic.go`, which keeps a copy of that rule.
- **The operator's inbox on the dashboard**, in `people.go`, which lists every open thread the operator did not write on last.
- **The digest's answers**, in `answer.go`: a decision ends a pending recommendation, so that a later entry by the operator is not recorded as overruling it. A decision becomes no digest entry, since the digest holds what the operator answered.

An entry by `delegate` without the mark changes none of these: the thread awaits whom it did before.

Leave `flai/internal/metrics/waiting.go` as it is. A decision ends a thread's wait there already, as any other author's answer does, and `design/system/metrics.md` changes only with an ADR.

## Done when

- Tests decide a thread with a recommendation pending and one with none, and find it in neither inbox as the operator's, in the asking agent's as `you`, and not in the orchestrator's pack.
- Tests find the event for the asking agent once, and no event for the orchestrator.
- Failure cases are covered: an unmarked entry by `delegate`, with a recommendation pending and with none; a thread on which an agent asked again after the decision, which awaits the operator again; and a thread on no item.
- A test has the operator write after a decision on a recommendation, and finds an answer in the digest and no overruled recommendation.
- `flai test` passes on the paths.

## Notes
