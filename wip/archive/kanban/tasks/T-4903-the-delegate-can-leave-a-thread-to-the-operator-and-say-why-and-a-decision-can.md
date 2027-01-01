---
id: T-4903
type: task
nature: feature
title: The delegate can leave a thread to the operator and say why, and a decision can name an act that only the operator can carry out
status: done
parent: S-1138
owner: alex
created: 2027-01-01T02:19:25Z
updated: 2027-01-01T14:00:57Z
transitions:
  - to: ready
    at: 2027-01-01T13:51:24Z
    by: agent-S-1138
  - to: in-progress
    at: 2027-01-01T13:51:24Z
    by: agent-S-1138
  - to: done
    at: 2027-01-01T14:00:57Z
    by: agent-S-1138
stream: S-1138
tags: [cli]
touches: [flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/threads/decide.go, flai/internal/threads/decide_test.go, flai/internal/threads/answered.go, flai/internal/threads/owner.go, flai/internal/check/check.go, flai/internal/check/hostchecks_external_test.go, flai/internal/check/scope.go, flai/internal/mcpserver/server.go, flai/internal/serve/agents_test.go, flai/internal/serve/plan.go, flai/internal/serve/role.go, flai/internal/threads/act_test.go, flai/internal/threads/leave.go, flai/internal/threads/leave_test.go]
after: [T-4902]
usage:
  source: log
  seconds: 573
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 2834
      output: 19233
      cache_read: 1922870
      cache_write: 108397
      cost: 1.5568
---
# T-4903 The delegate can leave a thread to the operator and say why, and a decision can name an act that only the operator can carry out

## Work

Give the threads package the two things the delegate cannot yet say: that it leaves a thread, and that its decision waits for an act. ADR-0433 sections 6 and 7. No command yet. It waits for T-4902, whose mark it sets on an unmarked thread, and which changes the same two files.

**Leaving a thread** writes an entry headed `### <time> delegate (left)`, in `decide.go` beside the decision. It decides nothing, and there are three reasons:

| Reason | What it takes | What flai checks |
|--------|---------------|------------------|
| It needs a credential | What is needed, in words | The thread has no such mark yet. flai writes the `Needs a credential:` paragraph in this entry |
| It is about the delegate itself | Why | Nothing more: this is the delegate's to judge |
| Its class is off | The classes it fits | At least one of them is off. With all of them on, the delegate is told to decide. On a waiver ask and a permission prompt flai sets the class itself |

- The entry says in one line that the thread is the operator's, and why.
- The thread's status stays as it was, a pending recommendation stays pending, and the thread still awaits the operator. The entry is no answer and no reply to anyone who reads the thread through this package.
- It is refused, writing nothing, where a decision is refused for the thread and not for its class: a resolved thread, one the delegate opened, one the operator answered since the question was last asked. So is a text with a secret's shape.
- A thread the delegate left already is not left again for the same reason.
- T-4885 refuses an author name that ends in a mark. Add `(left)` to those marks.

**One exported answer says whether a leave stands**, given the classes as they are now. A leave for a credential or about the delegate stands while the thread is open. One for a class stands until every class it names is on. Each ends once the operator has answered and an agent asks again, since that is a new question. A recommendation written after the leave does not end it.

**An act that is the operator's** is an optional part of a decision: the paragraph `Act:`, which says what to do in words. A decision with one is made, so the thread is no longer there to be decided. The act is not done, so the thread stays open and awaits the operator, until they write on it or resolve it. Until then nobody is answered: not the agent that asked, nor a story in review. Every other decision does what it did.

**A thread marked for the operator alone**, by its opener or on its pending recommendation, may be decided while its class is on. The mark says that only the operator can carry out the answer, so flai asks the decision to say so: it names the act, or says that there is none, such as when the answer is no. One that says neither is refused. A waiver ask carries the mark too, and there nothing need be said.

Carry all of it as data on the entry and in the thread's view: that it is a leave, its reason, its classes, what credential is needed, the act, and whether the act still waits.

## Done when

- Tests leave a thread for each reason, read each entry back with its fields, and find the status, the pending recommendation, and the operator as the one awaited unchanged.
- Tests cover when a leave stands: with the class off, turned on, and two classes with one on; after the operator's answer; after an agent asked again; and after a later recommendation.
- Tests decide a thread with an act, and find it open, awaiting the operator, with no answer for the asking agent and no operator's reply on a story in review. After the operator writes, both are there.
- Tests decide a marked thread, by the opener's mark and by the recommendation's, with an act and with none, and refuse one that says neither.
- Failure cases are covered, each with the file unchanged: a class leave with every class on, a second leave for the same reason, a credential leave that does not say what is needed, a secret's shape in each new field, an unreadable manifest, and a decision with an act on a permission prompt.
- An entry by `delegate` with neither mark, and an author name that ends in `(left)`, are neither a leave nor accepted as one.
- `flai test` passes on the paths.

## Notes
