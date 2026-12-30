---
id: T-4667
type: task
nature: improvement
title: Over HTTP, a call that presents a run's credential is judged by the guard as that run's role
status: done
parent: S-1086
owner: alex
created: 2026-12-30T06:01:32Z
updated: 2026-12-30T06:40:01Z
transitions:
  - to: ready
    at: 2026-12-30T06:39:30Z
    by: system-flow
  - to: in-progress
    at: 2026-12-30T06:39:31Z
    by: system-flow
  - to: done
    at: 2026-12-30T06:40:01Z
    by: system-flow
stream: S-1086
tags: [flai]
touches: [flai/cmd/mcp_http.go, flai/cmd/mcp_judge.go, flai/cmd/mcp_judge_test.go, flai/cmd/mcp_http_test.go, flai/cmd/guard.go, docs/users/flai-reference.md]
after: [T-4664, T-4665, T-4666]
usage:
  source: log
  seconds: 30
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-6
      input: 4
      output: 54
      cache_read: 46820
      cache_write: 13746
      cost: 0.0473
---
# T-4667 Over HTTP, a call that presents a run's credential is judged by the guard as that run's role

## Work

Waits for T-4664, whose run record it reads; for T-4665, whose option it sets; and for T-4666, which changes `flai/cmd/guard.go` and the reference before it.

- In `mcpHTTPServer`, give a bound caller's server a judge that builds a `guard.Guard` for the run at each call and asks `guard.Decide`. An unbound caller's server gets none.
- Take what `guardRole` reads of a project, the role file, the permissions, the workflow, and the threads' openers, out of the hook's working directory and environment, so that the hook and the judge fill a `Guard` with one function from a repository and a role.
- Fill the rest from the run: its role and item, or its story, its agent and session, and, for the assistant's turn, what was allowed for its message.
- Read the run, the role file, and the manifest at each call: the server is kept per agent name, and the assistant's next turn in a conversation has the same name and may be allowed less.
- Log each refusal at `warn` with the agent, the role, and the tool, and never the bearer or the arguments. Log an orchestrator's refusal in its activity document as the hook does.
- Say it in the help of `flai mcp http`, and write the reference again with `make flai-reference`.

## Done when

- A test reproduces I-0478: over HTTP, with the credential of a running planner, analyzer, curator, defined role, and assistant's turn, `item_edit`, `item_move`, `thread_resolve`, and `story_start` are refused wherever the role's file does not list them, and nothing is written. The test fails on the code before this task.
- Tests show each role's listed calls still answered, such as a planner's `item_move` to backlog and a draft story from `item_new`, and `item_move` to ready refused it.
- `release_publish` is refused to an assistant's turn while `publish_repos` is neither on nor allowed for its message, answered when either holds, and refused again to the next turn when only the last message allowed it.
- Tests cover a role file that does not parse, where reads pass and writes are refused; a run no longer in the state when the judge looks, whose writes are refused; a permission turned off between two calls of one session; and a story's agent, whose own tools still answer.
- The project token's caller keeps the tools it has today, and `TestMCPOverHTTPOffersEveryToolStdioDoes` passes.
- `flai test` passes on the changed paths.

## Notes

`flai/cmd/mcp_http_test.go` holds the two tests to follow, `TestMCPOverHTTPGivesTheOrchestratorsRoleOnlyToItsRunsCredential` and `TestMCPOverHTTPGivesTheAssistantsRoleOnlyToItsTurnsCredential`. A state that cannot be read binds no caller (`mcpBind`), so such a request is refused with 401 before the judge.
