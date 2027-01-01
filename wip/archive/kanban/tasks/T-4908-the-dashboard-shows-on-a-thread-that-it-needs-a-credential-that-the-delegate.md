---
id: T-4908
type: task
nature: feature
title: The dashboard shows on a thread that it needs a credential, that the delegate left it, or that an act is the operator's to do
status: done
parent: S-1138
owner: alex
created: 2027-01-01T02:20:07Z
updated: 2027-01-01T14:18:19Z
transitions:
  - to: ready
    at: 2027-01-01T14:01:47Z
    by: agent-S-1138
  - to: in-progress
    at: 2027-01-01T14:01:47Z
    by: agent-S-1138
  - to: done
    at: 2027-01-01T14:18:19Z
    by: agent-S-1138
stream: S-1138
tags: [dashboard]
touches: [flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, design/components/flaiover/src/lib/components/Threads.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4903]
usage:
  source: log
  seconds: 992
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1705
      output: 11569
      cache_read: 1156697
      cache_write: 65206
      cost: 0.9365
---
# T-4908 The dashboard shows on a thread that it needs a credential, that the delegate left it, or that an act is the operator's to do

## Work

Show the operator on the thread itself what it wants of them. It waits for T-4903, from which the thread's view carries the marks as data. flai reads the marks off the entry, so the page would otherwise draw a leave as a plain reply by `delegate`.

- **A badge on the entry** in which the delegate left the thread, `left to you`, beside the author as a recommendation and a decision have theirs, and on the agents' side of the thread.
- **One line above the entries** while the thread is open and the case holds:
  - it needs a credential, with what is needed, and that the credential itself is never written on the thread;
  - the delegate decided, and this act is the operator's, with the act, and that a reply or a resolve says it is done.
- The **Confirm** button stays on a thread that was left with a recommendation pending, since only the operator answers there.

Add examples of the three to the component's examples. Describe the badge and the line in the dashboard's design, where the threads' view is, and in its guide. In the guide's table of the orchestrator's settings, say that `confirm_after` does nothing while the delegate is on.

The inbox's own lines come from flai, and the ledger's page is a story of its own. Add neither here.

## Done when

- Tests find the badge on a leave and on no other entry, and the line for each of the two cases, gone once the thread is resolved or the act is done.
- Tests find the **Confirm** button on a left thread with a recommendation pending, and none on a decision whose act waits.
- Failure cases are covered: a page served by a flai older than this story, whose threads carry none of the fields, draws as before; and a reply that flai refuses leaves the line where it was, with the reason.
- `flai check` passes the component's examples.
- `flai test` passes on the paths.

## Notes
