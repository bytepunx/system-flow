---
id: T-4833
type: task
nature: improvement
title: The strategic roles' files and tests move to a package over the launcher and the jobs
status: backlog
parent: S-1128
owner: agent
created: 2026-12-31T13:03:40Z
updated: 2026-12-31T13:03:40Z
transitions: []
stream: S-1128
tags: [cli]
touches: [flai/internal/serve/analysis_schedule.go, flai/internal/serve/analysis_schedule_test.go, flai/internal/serve/analyze.go, flai/internal/serve/analyze_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/assistanthost.go, flai/internal/serve/assistanthost_test.go, flai/internal/serve/assistantwatch.go, flai/internal/serve/assistantwatch_test.go, flai/internal/serve/builtin_triggers_test.go, flai/internal/serve/candidates.go, flai/internal/serve/candidates_test.go, flai/internal/serve/confirm.go, flai/internal/serve/confirm_test.go, flai/internal/serve/curate.go, flai/internal/serve/curate_schedule.go, flai/internal/serve/curate_schedule_test.go, flai/internal/serve/curate_test.go, flai/internal/serve/formula_schedule.go, flai/internal/serve/formula_schedule_test.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_confirm_test.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/orchestrate_hold_test.go, flai/internal/serve/orchestrate_quiet_test.go, flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/orchestrate_timeout.go, flai/internal/serve/orchestrate_timeout_test.go, flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/internal/serve/plancandidates.go, flai/internal/serve/plancandidates_test.go, flai/internal/serve/planner_triggers_test.go, flai/internal/serve/readyempty.go, flai/internal/serve/readyempty_test.go, flai/internal/serve/refused_thread.go, flai/internal/serve/refused_thread_test.go, flai/internal/serve/replan.go, flai/internal/serve/replan_test.go, flai/internal/serve/role.go, flai/internal/serve/role_events.go, flai/internal/serve/role_events_test.go, flai/internal/serve/role_schedule.go, flai/internal/serve/role_schedule_test.go, flai/internal/serve/role_test.go, flai/internal/serve/serve.go, flai/internal/serve/starved.go, flai/internal/serve/starved_test.go, flai/cmd/plan.go, flai/cmd/analyze.go, flai/cmd/curate.go, flai/cmd/role.go, flai/cmd/assistant.go, flai/cmd/mcp_judge.go, flai/internal/mcpserver/orchestrator_threads_test.go, flai/domains.yaml]
---
# T-4833 The strategic roles' files and tests move to a package over the launcher and the jobs

## Work

Criteria 1, 3, and 5. It waits for nothing.

Names the host files use of the roles', such as `repositories`, `isRepository`, `candidateDepth`, and `outputRunner`, are the registry's and not a role's: put them with the code that finds projects. Then move the roles' files and tests with `git mv`, export what `serve` and the commands call, and point `flai plan`, `analyze`, `curate`, `role`, and `assistant` at the package.

The role files on disk, the built-in triggers, and the start prompts do not change.

## Done when

- `go list -deps` on the package does not show `serve`.
- The narrative holds the count of test functions before and after, and the two are equal.
- The tests of `./internal/serve`, the new package, `./internal/mcpserver`, and `./cmd` pass, those that need real git too.

## Notes
