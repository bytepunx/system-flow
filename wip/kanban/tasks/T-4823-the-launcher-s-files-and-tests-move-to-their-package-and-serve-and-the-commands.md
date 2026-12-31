---
id: T-4823
type: task
nature: improvement
title: The launcher's files and tests move to their package, and serve and the commands call it
status: backlog
parent: S-1122
owner: agent
created: 2026-12-31T13:02:46Z
updated: 2026-12-31T13:03:19Z
transitions: []
stream: S-1122
tags: [cli]
touches: [flai/internal/serve/activity.go, flai/internal/serve/activity_test.go, flai/internal/serve/agent_events.go, flai/internal/serve/agent_events_test.go, flai/internal/serve/agents.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_harness.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_launch_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_state.go, flai/internal/serve/agents_state_test.go, flai/internal/serve/agents_test.go, flai/internal/serve/budget.go, flai/internal/serve/budget_test.go, flai/internal/serve/budget_thread.go, flai/internal/serve/budget_thread_test.go, flai/internal/serve/claudecheck.go, flai/internal/serve/claudecheck_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go, flai/internal/serve/gateway_test.go, flai/internal/serve/limit.go, flai/internal/serve/limit_test.go, flai/internal/serve/proc_linux_test.go, flai/internal/serve/proc_unix.go, flai/internal/serve/proc_windows.go, flai/internal/serve/reply_read.go, flai/internal/serve/reply_read_test.go, flai/internal/serve/restart.go, flai/internal/serve/restart_test.go, flai/internal/serve/serve.go, flai/internal/serve/start.go, flai/internal/serve/start_test.go, flai/internal/serve/stop.go, flai/internal/serve/stop_test.go, flai/internal/serve/stream.go, flai/internal/serve/stream_test.go, flai/internal/serve/usage.go, flai/internal/serve/usage_test.go, scripts/gateway-smoke.sh, scripts/litellm.sh, flai/domains.yaml]
after: [T-4822]
---
# T-4823 The launcher's files and tests move to their package, and serve and the commands call it

## Work

Criteria 1, 3, 4, and 5. Its place in the plan: after the methods are functions, when a move changes names and imports only.

Move the files and their tests with `git mv`, and export what the first task settled. `proc_unix.go` and `proc_windows.go` keep their build constraints. Shared test helpers, such as `agentLab`, `syncBuffer`, and `waitFor`, go to the package of test helpers.

`TestGateway` drives the launcher, so it moves too. Point `scripts/gateway-smoke.sh` at its new package and correct the path in `scripts/litellm.sh`. The commands that use `serve.AgentRun`, `serve.AgentState`, and the budget's names either follow or read them through an alias in `serve`: choose the one that leaves the fewest files changed, and say which in the narrative.

Add the boundary test in `serve`.

## Done when

- `go list -deps` on the package shows neither `serve` nor a role, and it builds for Windows with `GOOS=windows go vet`.
- The narrative holds the count of test functions before and after, equal but for the boundary test.
- The boundary test covers an agent started, one that ends with its work done, one that fails and is restarted, one refused, and a start held by a spent budget.
- `go test -list TestGateway` finds the gateway test in the package the script names.
- The tests of `./internal/serve`, the new package, `./cmd`, and `./internal/mcpserver` pass, those that need real git too.

## Notes
