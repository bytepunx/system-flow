---
id: T-4941
type: task
nature: feature
title: flai thread decide and thread_decide state the summary rules in their help, and refuse a decision that breaks one before anything is written
status: done
parent: S-1142
owner: alex
created: 2027-01-01T02:48:20Z
updated: 2027-01-01T18:58:19Z
transitions:
  - to: ready
    at: 2027-01-01T18:48:57Z
    by: agent-S-1142
  - to: in-progress
    at: 2027-01-01T18:48:57Z
    by: agent-S-1142
  - to: done
    at: 2027-01-01T18:58:19Z
    by: agent-S-1142
stream: S-1142
tags: [cli]
touches: [flai/cmd/thread_decide.go, flai/cmd/thread_decide_test.go, flai/internal/mcpserver/thread_decide.go, flai/internal/mcpserver/thread_decide_test.go, docs/users/flai-reference.md]
after: [T-4939]
usage:
  source: log
  seconds: 562
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 167
      output: 6655
      cache_read: 816350
      cache_write: 58719
      cost: 0.7668
---
# T-4941 flai thread decide and thread_decide state the summary rules in their help, and refuse a decision that breaks one before anything is written

## Work

Let the delegate know the rules before it writes, and learn from the refusal what to shorten. It waits for T-4939, which makes the refusal.

- The help of `--verdict` and `--reason` states each limit, and that a verdict takes no ID. The descriptions of the same arguments of `thread_decide` say the same. Take the numbers from the threads package, so that no second copy of them can go stale.
- The refusal reaches the caller whole, with every rule broken, by command and by tool.
- A decision of any form is refused before its first write. That counts most for a waiver, which is written on the story before the thread: a reason over the limit must leave no waiver behind.

S-1137 adds the forms that waive, allow, deny, and accept. This story does not wait for it. If those forms are not on main yet, leave their tests out, and say so in the narrative and in a message to that story's agent, who then adds them.

If a test or a fixture of another package now writes a decision that breaks a rule, shorten its text, and leave the rule as it is.

Regenerate the command reference in the same commit, since a test compares it with the command's help.

## Done when

- Tests refuse, by the command and by the tool, a decision with no verdict, a verdict over the limit, one with an ID, and a reason over the limit. Both give the same lines, and a decision that breaks two rules gives both.
- Tests shorten the refused text and find the same call taken.
- Tests refuse each form of a decision that is on main when it breaks a rule, with nothing written. For a waiver, they find none on the story and no entry on the thread.
- Failure cases are covered: an empty verdict, an empty reason, and a source that does not exist beside a verdict over the limit, where nothing is written.
- A test finds the limits in the command's help and in the tool's description.
- `flai test` passes on the paths, and on each package that writes a decision in its tests.

## Notes
