---
id: T-4823
type: task
nature: improvement
title: The launcher's files and tests move to their package, and serve and the commands call it
status: backlog
parent: S-1122
owner: agent
created: 2026-12-31T13:02:46Z
updated: 2026-12-31T13:57:28Z
transitions: []
stream: S-1122
tags: [cli]
touches: [flai/internal/serve/activity.go, flai/internal/serve/activity_test.go, flai/internal/serve/agent_events.go, flai/internal/serve/agent_events_test.go, flai/internal/serve/agents.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_harness.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_launch_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_state.go, flai/internal/serve/agents_state_test.go, flai/internal/serve/agents_test.go, flai/internal/serve/budget.go, flai/internal/serve/budget_test.go, flai/internal/serve/budget_thread.go, flai/internal/serve/budget_thread_test.go, flai/internal/serve/claudecheck.go, flai/internal/serve/claudecheck_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go, flai/internal/serve/gateway_test.go, flai/internal/serve/limit.go, flai/internal/serve/limit_test.go, flai/internal/serve/proc_linux_test.go, flai/internal/serve/proc_unix.go, flai/internal/serve/proc_windows.go, flai/internal/serve/reply_read.go, flai/internal/serve/reply_read_test.go, flai/internal/serve/restart.go, flai/internal/serve/restart_test.go, flai/internal/serve/serve.go, flai/internal/serve/start.go, flai/internal/serve/start_test.go, flai/internal/serve/stop.go, flai/internal/serve/stop_test.go, flai/internal/serve/stream.go, flai/internal/serve/stream_test.go, flai/internal/serve/usage.go, flai/internal/serve/usage_test.go, flai/internal/serve/commit.go, flai/internal/serve/commit_test.go, flai/internal/serve/mcpbind.go, flai/internal/serve/mcpbind_test.go, flai/internal/serve/hold_test.go, flai/internal/serve/default_agent_test.go, flai/internal/serve/mcpwait_test.go, flai/internal/serve/mcpwait_next_test.go, flai/internal/serve/handover_test.go, flai/internal/serve/testdata/opencode-run.jsonl, flai/internal/serve/base.go, flai/internal/serve/base_test.go, flai/internal/serve/launcher_test.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/analyze.go, flai/internal/serve/assistant.go, flai/internal/serve/assistantwatch.go, flai/internal/serve/checks.go, flai/internal/serve/curate.go, flai/internal/serve/curate_schedule.go, flai/internal/serve/imagejob.go, flai/internal/serve/merger.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/orchestrate_timeout.go, flai/internal/serve/plan.go, flai/internal/serve/plancandidates.go, flai/internal/serve/refused_thread.go, flai/internal/serve/replan.go, flai/internal/serve/resolvejob.go, flai/internal/serve/role.go, flai/internal/serve/role_events.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/analysis_schedule_test.go, flai/internal/serve/analyze_test.go, flai/internal/serve/assistant_test.go, flai/internal/serve/curate_schedule_test.go, flai/internal/serve/curate_test.go, flai/internal/serve/dated_block_test.go, flai/internal/serve/merger_test.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/orchestrate_hold_test.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/orchestrate_timeout_test.go, flai/internal/serve/plan_test.go, flai/internal/serve/refused_thread_test.go, flai/internal/serve/review_wait_test.go, flai/internal/serve/role_test.go, flai/internal/serve/serve_test.go, flai/internal/serve/verifyjob_test.go, flai/internal/usage/litellm_test.go, flai/internal/usage/openrouter_test.go, flai/internal/mcpserver/server.go, scripts/gateway-smoke.sh, scripts/litellm.sh, scripts/README.md, flai/domains.yaml]
after: [T-4822, T-4847]
---
# T-4823 The launcher's files and tests move to their package, and serve and the commands call it

## Work

Criteria 1, 3, 4, and 5. Its place in the plan: after the methods are functions, when a move changes names and imports only.

Move the files and their tests with `git mv`, and export what the first task settled. `proc_unix.go` and `proc_windows.go` keep their build constraints. The shared test helpers are apart since T-4847. Each package keeps a small lab over its own launcher.

`TestGateway` drives the launcher, so it moves too. Point `scripts/gateway-smoke.sh` at its new package and correct the path in `scripts/litellm.sh`. The commands that use `serve.AgentRun`, `serve.AgentState`, and the budget's names either follow or read them through an alias in `serve`: choose the one that leaves the fewest files changed, and say which in the narrative.

Add the boundary test in `serve`.

## Done when

- `go list -deps` on the package shows neither `serve` nor a role, and it builds for Windows with `GOOS=windows go vet`.
- The narrative holds the count of test functions before and after, equal but for the boundary test.
- The boundary test covers an agent started, one that ends with its work done, one that fails and is restarted, one refused, and a start held by a spent budget.
- `go test -list TestGateway` finds the gateway test in the package the script names.
- The tests of `./internal/serve`, the new package, `./cmd`, and `./internal/mcpserver` pass, those that need real git too.

## Notes

Added by planner-S-1122 on 2026-12-31, from a scan of the names each file uses. Nothing was compiled. The sentences on the test helpers in the Work were changed as TH-1811 approved.

- **What it waits for.** T-4846 and T-4847 come between T-4822 and this task. They convert the methods on `Dir`, cut the options, and sort the tests, so that this is a move.
- **An alias leaves the fewest files changed.** 37 files of `flai/cmd` and one test of `mcpserver` use the launcher's exported names. With each name kept in `serve`'s `base.go`, as S-1119 does, none of them changes, so none is in the touches. An alias does not carry an unexported method, so the 20 source files and 18 test files of `serve` that call one, such as `run.live()`, change and are in the touches.
- **More files move than the Work names.** `commit.go` starts a story's agent, as `start.go` does. `mcpbind.go` serves `container.go`. `hold_test.go`, `default_agent_test.go`, `mcpwait_test.go`, `mcpwait_next_test.go`, and `handover_test.go` test the launcher.
- **Two guards read a folder, and would pass over what leaves it with nothing failing:**
  - `operator_text_test.go` parses the folders its `opScanned` lists. Add the new package, and rename the entries of `notForTheOperator` whose declarations moved.
  - `TestOnlyThePaidChecksAreNamedTestGateway` in `gateway_test.go` reads the test files of its own folder. Have it read `serve`'s as well, or a test there named `TestGateway…` runs in no tier unseen.
- **Paths in words:** `scripts/README.md`, two test files of `flai/internal/usage`, and a comment in `flai/internal/mcpserver/server.go` name files that move.
- **The count to compare.** `serve` had 1,236 test functions on 2026-12-31. Count again at the start.
