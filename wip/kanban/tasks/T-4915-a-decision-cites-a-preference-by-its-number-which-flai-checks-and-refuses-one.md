---
id: T-4915
type: task
nature: feature
title: A decision cites a preference by its number, which flai checks, and refuses one that is unknown or struck
status: backlog
parent: S-1139
owner: alex
created: 2027-01-01T02:26:09Z
updated: 2027-01-01T02:26:33Z
transitions: []
stream: S-1139
tags: [cli]
touches: [flai/internal/threads/decide.go, flai/internal/threads/decide_test.go, flai/cmd/thread_decide.go, flai/cmd/thread_decide_test.go, flai/internal/mcpserver/thread_decide.go, flai/internal/mcpserver/thread_decide_test.go, docs/users/flai-reference.md]
after: [T-4912]
---
# T-4915 A decision cites a preference by its number, which flai checks, and refuses one that is unknown or struck

## Work

Let the source of a decision be a preference's number: `--source P-03`, and the same in `thread_decide`. It waits for T-4912, whose reading says which numbers apply. It builds on the decision S-1136 writes in `flai/internal/threads/decide.go`.

- flai turns the number into the record's path and the entry's heading, and writes the source as on any decision. A reader of the thread, and later the ledger, then finds the entry by its link.
- It takes the number in either case and with any zeros, as flai takes every ID.
- The record is read as it stands at the decision, in the main checkout.
- A number that is unknown, or struck, is refused and nothing is written. The refusal says which, and to cite another source or none. So is the record's path with such an entry as its heading.
- A record that has a problem refuses only a citation of an entry the problem is on.
- A project without the record refuses a number, saying that it has no preferences.

Only the source of a decision takes a number. A reply or a recommendation still cites the path and the heading.

Give the threads package one answer more, which the command in T-4917 needs: whether the operator answered on a thread after a decision of the delegate's, which is how they reverse one today.

Say in the help of `--source` and in the tool's description that it takes a number, and regenerate the command reference in the same commit.

## Done when

- Tests cite an entry by its number, by command and by tool, as `P-03` and as `p-3`, and read the same source back from the thread as from one that gives the path and the heading.
- Tests refuse an unknown number, a struck one by number and by path, one on a broken entry, and one in a project without the record. The thread's file is unchanged after each.
- A test strikes an entry after a decision cited it, and finds that decision as it was.
- Tests cover the operator's answer after a decision: none, one before it, one after it, a confirmation after it, and an entry by anyone else.
- `flai test` passes on the paths.

## Notes
