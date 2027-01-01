---
id: T-4875
type: task
nature: feature
title: flai guard lets the delegate read, log, file or count an issue, and make a draft story of an issue, and refuses it every other write
status: done
parent: S-1134
owner: alex
created: 2027-01-01T01:49:13Z
updated: 2027-01-01T03:47:29Z
transitions:
  - to: ready
    at: 2027-01-01T02:44:20Z
    by: system-flow
  - to: in-progress
    at: 2027-01-01T02:44:21Z
    by: system-flow
  - to: done
    at: 2027-01-01T03:47:29Z
    by: system-flow
stream: S-1134
tags: [cli]
touches: [flai/internal/guard/roles.go, flai/internal/guard/delegate_test.go, flai/cmd/guard.go, flai/cmd/guard_roles_test.go, flai/cmd/mcp_judge_test.go, docs/users/flai-reference.md, design/workflows/roles/delegate.md, docs/operators/settings.md, flai/cmd/prime.go, flai/internal/guard/call.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/internal/metrics/testdata/good/design/workflows/roles/delegate.md, flai/internal/roles/baseline/delegate.md, flai/internal/workitem/activity.go, flai/internal/workitem/activity_test.go, template/root/design/workflows/roles/delegate.md]
after: [T-4874]
usage:
  source: log
  seconds: 3788
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 796
      output: 33010
      cache_read: 3197068
      cache_write: 289995
      cost: 2.9465
---
# T-4875 flai guard lets the delegate read, log, file or count an issue, and make a draft story of an issue, and refuses it every other write

## Work

Hold the delegate to its role file as the guard holds the merger: a built-in role, held to flai's baseline file when the project has none. It waits for T-4874, whose file says what the role may do.

Add its verb, `decide`, to the built-in roles the guard holds to a file, in `flai/internal/guard/roles.go`. The file words each refusal. End a refusal with what the delegate can do instead: leave the thread to the operator and say so with `activity_log`. The ending a defined role gets, to ask with `thread_open`, is wrong here, since the delegate may not open one.

Say in `flai guard`'s help what the role may do, and regenerate the reference.

Write no other rule. The commands that decide a thread come with the grants they need.

## Done when

- Tests let the delegate read with the harness's tools, flai's reading commands and MCP tools, and git's reads; call `activity_log`; and file, count, and make a draft story of an issue, by MCP tool and by command.
- Tests refuse it, by MCP tool and by command where both exist: an edit of any file; a write from the shell; a thread opened, answered, recommended on, confirmed, or resolved; an item made, edited, or moved; a criterion ticked or waived; an acceptance; a publish; a manifest setting; a host action; and git's writes. Its sub-agents are refused the same.
- Failure cases are covered: a project that cannot be read, one with no role file, and one whose file does not parse, where the last is refused every write.
- The same calls over HTTP with the run's credential get the same answers.
- `flai test` passes on the paths.

## Notes
