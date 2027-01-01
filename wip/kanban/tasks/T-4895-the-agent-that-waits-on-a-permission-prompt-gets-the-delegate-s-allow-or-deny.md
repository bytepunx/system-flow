---
id: T-4895
type: task
nature: feature
title: The agent that waits on a permission prompt gets the delegate's allow or deny, for that one path and call
status: done
parent: S-1137
owner: alex
created: 2027-01-01T02:10:07Z
updated: 2027-01-01T15:48:36Z
transitions:
  - to: ready
    at: 2027-01-01T15:27:21Z
    by: agent-S-1137
  - to: in-progress
    at: 2027-01-01T15:27:22Z
    by: agent-S-1137
  - to: done
    at: 2027-01-01T15:48:36Z
    by: agent-S-1137
stream: S-1137
tags: [cli]
touches: [flai/internal/ask/ask.go, flai/internal/ask/ask_test.go, flai/internal/mcpserver/permission.go, flai/internal/mcpserver/permission_test.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/thread_sendback_test.go, flai/internal/agreement/changes.go, flai/internal/ask/delegate_test.go, flai/internal/threads/decide_forms.go]
after: [T-4894]
usage:
  source: log
  seconds: 1274
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 286
      output: 23493
      cache_read: 1639090
      cache_write: 272351
      cost: 2.332
---
# T-4895 The agent that waits on a permission prompt gets the delegate's allow or deny, for that one path and call

## Work

`flai/internal/ask/ask.go` holds a write and reads the thread for an owner's answer. Have it take a decision of the delegate's beside that (ADR-0433 section 5, ADR-0097). It waits for T-4894, which writes the allow and the deny as data on the entry.

- **Only a decision flai wrote counts.** An entry by an author named `delegate` without the mark is passed over, as any other agent's is. So is a decision that is neither an allow nor a deny.
- **For that one write.** The thread already stands for one agent, one path, and one change, and the same call finds it again. Keep that: a decision answers no other write, and a changed edit asks anew.
- **The first answer wins**, the owner's or the delegate's, as today between two owners.
- **What the agent reads.** An allow lets the write through. A deny refuses it with the delegate's reason, and says the delegate refused, not the operator. The thread is resolved with the delegate named.
- **An allow stands once it is given.** If the operator turns the class off before the agent makes the write again, this one write still passes and the next one waits for them.

Leave the request's own text as it is. An earlier ask is found by that text, so a changed word would open a second thread for each write asked about before an upgrade.

Auto-approve is judged before the thread and stays as it is: with it on, a write asks nobody.

The description of the MCP tool `permission_prompt` says whose answer counts. Add the delegate's there. The same hold serves every harness, so no harness needs a change of its own.

## Done when

- Tests hold a write, decide it, and find it let through or refused in the same call, and in a later call when the first one timed out.
- Tests find the operator's name in neither the refusal nor the resolve of a decided prompt.
- Failure cases are covered: an entry by `delegate` without the mark, a decision on another path's thread, a second edit of the same path after an allow, a thread that cannot be read for a moment, and a hold that ends with no answer.
- A test finds that with the class off the prompt is undecided and an owner's `allow` still answers it.
- A test finds that with auto-approve on no thread opens.
- Tests of `flai serve` start the agent that ended on the prompt once it is decided, and leave a story in review where it is when its waiver is granted in full.
- `flai test` passes on the paths, and `flai test race` passes, since the hold is concurrent code.

## Notes
