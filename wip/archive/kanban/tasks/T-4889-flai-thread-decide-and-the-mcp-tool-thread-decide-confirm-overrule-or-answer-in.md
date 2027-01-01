---
id: T-4889
type: task
nature: feature
title: flai thread decide and the MCP tool thread_decide confirm, overrule, or answer, in a session flai serve started as the delegate and no other
status: done
parent: S-1136
owner: alex
created: 2027-01-01T02:03:34Z
updated: 2027-01-01T11:49:19Z
transitions:
  - to: ready
    at: 2027-01-01T10:52:33Z
    by: agent-S-1136
  - to: in-progress
    at: 2027-01-01T10:52:33Z
    by: agent-S-1136
  - to: done
    at: 2027-01-01T11:49:19Z
    by: agent-S-1136
stream: S-1136
tags: [cli]
touches: [flai/cmd/thread.go, flai/cmd/thread_decide.go, flai/cmd/thread_decide_test.go, flai/internal/mcpserver/thread_decide.go, flai/internal/mcpserver/thread_decide_test.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/server.go, docs/users/flai-reference.md, flai/cmd/mcp_http.go, flai/internal/mcpserver/server_test.go, flai/internal/mcpserver/folder_test.go, docs/operators/settings.md, design/system/flai-cli.md]
after: [T-4886]
usage:
  source: log
  seconds: 3406
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 7868
      output: 42595
      cache_read: 4482964
      cache_write: 381154
      cost: 4.1826
---
# T-4889 flai thread decide and the MCP tool thread_decide confirm, overrule, or answer, in a session flai serve started as the delegate and no other

## Work

Give the decision its command and its MCP tool, over the one function T-4886 writes, which it waits for. Both take the same things and answer the thread as `flai thread reply` and `thread_reply` do.

- `flai thread decide <id>` takes `--confirm` or `--answer "<choice>"`, one of the two and not both. It takes `--verdict`, `--class`, which may be given more than once, `--passed-over`, which may too, `--reason`, and `--source <path>[#<heading>]`.
- It takes no `--by`. The author is always `delegate`.
- **Who may.** Only a session `flai serve` started as the delegate. In a shell that is the role and the mark `flai serve` sets in the run's environment, both of them. Over MCP it is the run's role, which for a call over HTTP comes from the run's credential and never from a name the caller gives.
- **Everyone else** is refused before the thread is read. The operator's own session is told to answer with `flai thread reply`, or to confirm with `flai thread confirm`. An agent is told to ask or recommend on the thread.
- `flai thread show` prints the mark on a decision's heading, as it does a recommendation's.

Add no host API method. The dashboard shows decisions and makes none.

The MCP server uses the threads package's answer to whether a question still awaits one, in place of its own copy of the rule in `server.go`. Say in the descriptions of `inbox`, `thread_get`, and `thread_reply` that a decision by the delegate is the answer, as the operator's is.

Regenerate `docs/users/flai-reference.md` in the same commit, since a test compares it with the command's help.

## Done when

- Tests make each of the three decisions by the command and by the tool, and find the same entry on the thread and the same JSON.
- Tests refuse the operator's own session, a story's agent, a sub-agent's run, each other role, a session with the delegate's role and no mark of `flai serve`, and a session made by hand over HTTP that names itself `delegate`. Nothing is written for any.
- Failure cases are covered: neither form given, both given, no such thread, a verdict or a reason left out, a source that does not exist, a class that is off, and a manifest that does not read.
- A test turns a class off while the MCP server runs, and the next decision in it is refused.
- The story's narrative shows the thread as answered after a decision.
- `flai test` passes on the paths.

## Notes
