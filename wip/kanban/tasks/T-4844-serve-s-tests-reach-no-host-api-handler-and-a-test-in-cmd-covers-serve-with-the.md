---
id: T-4844
type: task
nature: improvement
title: serve's tests reach no host API handler, and a test in cmd covers serve with the real ones
status: backlog
parent: S-1120
owner: alex
created: 2026-12-31T13:32:43Z
updated: 2026-12-31T13:36:40Z
transitions: []
stream: S-1120
tags: [cli]
touches: [flai/internal/serve/serve_test.go, flai/internal/serve/below_test.go, flai/internal/serve/candidates_test.go, flai/internal/serve/outdated_test.go, flai/internal/serve/projects_test.go, flai/internal/serve/mcp_test.go, flai/internal/serve/restart_test.go, flai/internal/hostapi/hostapi_test.go, flai/cmd/serve.go, flai/cmd/serve_methods_test.go, flai/domains.yaml]
after: [T-4817]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 9
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 3
          output: 20
          cache_read: 121190
          cache_write: 37450
          cost: 0.2036
---
# T-4844 serve's tests reach no host API handler, and a test in cmd covers serve with the real ones

## Work

The goal, and the part of criterion 2 that serve's tests hold up. It waits for T-4817, which puts the host methods on `Options`, where a test can set its own.

After T-4817 the code of `serve` reaches no handler, but its tests still do, in two ways. While they do, a change to a handler still selects `serve`, whose tests are among the slowest.

- **Six test files call `hostapi.Methods`**, 16 times in all: `serve_test.go`, `below_test.go`, `candidates_test.go`, `outdated_test.go`, `projects_test.go`, and `mcp_test.go`. They ask only `project.info` and, on a repository offered for import, `import.run`. Give them a small table of their own in `serve_test.go`, and have the import table call `imported` as the real one does.
- **`restart_test.go` imports `mcpserver`**, which imports the handlers. One test there holds an agent's MCP session. Keep the test and what it says of `serve`, and check the answer of the MCP tools in the tests of `mcpserver`. If that loses what the test is for, keep the import, list it in `flai/domains.yaml` as the rule for test files in `code-domains.md` says, and give the reason.

The real table then meets `serve` in no test, so add one in `flai/cmd`, where both are wired together: `flai serve`, started with the options `serve.go` gives it, answers a dashboard through the real handlers.

## Done when

- `go list -test -deps` on `./internal/serve` shows no handler, or only the listed exception.
- The new test in `flai/cmd` covers `project.info` answered for a project, a method that a repository offered for import does not have refused, and the error answered for a project whose manifest no longer loads.
- No test function of `serve` is lost: the narrative holds the count before and after.
- The tests of `./internal/serve`, `./internal/mcpserver`, and `./cmd` pass, those that need real git too.

## Notes

Added by planner-S-1120 on 2026-12-31, from a second reading of the tests. Nothing was compiled.

- **Keep the check of `flai_outdated`.** `TestServeSaysTheFlaiIsOlderThanTheProject` in `outdated_test.go` is the only test that `project.info` answers it. Asked of a small table, it would check the table. Move that check to `hostapi_test.go`, against the real handler, for a flai older than the project's newest release and for one that is not. The test's check of flai serve's log stays where it is.
- **Two test files also decode into `hostapi.ProjectInfo`:** `serve_test.go` and `outdated_test.go`. Decode into a small struct in `serve_test.go`. The contract package then needs no `ProjectInfo`, which brings `release` with it.
- **The tests of `mcpserver` already check most of what `restart_test.go` asks of the MCP tools.** In `server_test.go`, `TestWaitForEventsEndsAStorysAgentWithOnlyItsQuestionPending` covers the end on a question, and `TestWaitForEventsHoldsOnceTheQuestionIsAnswered` the wait that holds after the answer. Compare them with the test before writing another. If one is missing, add it there and add that file to the touches.
