---
id: T-4906
type: task
nature: feature
title: The inboxes and the orchestrator's pack keep a left thread with the operator, and show a decision's act as something to do
status: done
parent: S-1138
owner: alex
created: 2027-01-01T02:19:54Z
updated: 2027-01-01T14:18:06Z
transitions:
  - to: ready
    at: 2027-01-01T14:01:45Z
    by: agent-S-1138
  - to: in-progress
    at: 2027-01-01T14:01:46Z
    by: agent-S-1138
  - to: done
    at: 2027-01-01T14:18:06Z
    by: agent-S-1138
stream: S-1138
tags: [cli]
touches: [flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flai/internal/inbox/threadevents_test.go, flai/internal/hostapi/people.go, flai/internal/hostapi/people_test.go, flai/internal/context/strategic.go, flai/internal/context/strategic_test.go]
after: [T-4903]
usage:
  source: log
  seconds: 980
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1684
      output: 11427
      cache_read: 1142448
      cache_write: 64403
      cost: 0.925
---
# T-4906 The inboxes and the orchestrator's pack keep a left thread with the operator, and show a decision's act as something to do

## Work

Three places outside the threads package say whom a thread awaits: the agents' inbox, the operator's inbox on the dashboard, and the orchestrator's pack. It waits for T-4903, whose reading of a leave and of an act each one asks.

- **A thread the delegate left** awaits the operator in all three, as it did before the entry. The agent that asked is not told that it has an answer, and its thread is not listed as answered.
- **A decision whose act waits** awaits the operator too, and as something to do. The agents' inbox gives the act beside `awaiting: "operator"`, so that an agent can tell it from a question. The asking agent sees neither an answer nor a thread awaiting it, until the operator has written there.
- **The operator's inbox** says which it is, in the line each thread has. Where it reads today that someone wrote last, it reads that the thread needs a credential, and what; that the delegate left it, and why; or that the delegate decided and this act is theirs. A pending recommendation on a left thread is still offered to confirm.
- **The orchestrator's pack** leaves out a thread whose act waits, since nothing is left to recommend there. It keeps one that was left for a class, because the orchestrator may still recommend on it.

The reminders of `flai serve` and the block it writes on a waiting story both read the agents' inbox, so they follow. Change the source only where the threads package's answer does not already carry the case.

## Done when

- Tests leave a thread for each of the three reasons, with a recommendation pending and with none, and find it the operator's in all three places, with its line.
- Tests find a decided thread whose act waits in the operator's inbox with the act, in the agents' inbox with the act and as nobody else's, and not in the orchestrator's pack. After the operator writes, the asking agent has it and the operator does not.
- Tests find no `thread` event for the asking agent on a leave or on an act that waits, and one once the operator writes.
- Failure cases are covered: a thread on a document and on no item, a thread whose story cannot be read, and an act on a thread the operator resolved without a word, which is in no list.
- `flai test` passes on the paths.

## Notes
