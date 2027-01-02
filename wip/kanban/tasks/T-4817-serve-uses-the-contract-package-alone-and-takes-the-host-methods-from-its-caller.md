---
id: T-4817
type: task
nature: improvement
title: serve uses the contract package alone, and takes the host methods from its caller
status: backlog
parent: S-1120
owner: agent
created: 2026-12-31T13:01:54Z
updated: 2027-01-02T10:08:51Z
transitions: []
stream: S-1120
tags: [cli]
touches: [flai/internal/serve/agents_launch.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_state.go, flai/internal/serve/assistant.go, flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/commit.go, flai/internal/serve/budget_test.go, flai/internal/serve/candidates.go, flai/internal/serve/checks_config.go, flai/internal/serve/analysis_schedule_test.go, flai/internal/serve/checks_thread_test.go, flai/internal/serve/analyze_test.go, flai/internal/serve/components_test.go, flai/internal/serve/claudecheck.go, flai/internal/serve/forgemerge_test.go, flai/internal/serve/budget.go, flai/internal/serve/curate.go, flai/internal/serve/assistanthost_test.go, flai/internal/serve/curate_test.go, flai/internal/serve/analyze.go, flai/internal/serve/candidates_test.go, flai/internal/serve/lane_test.go, flai/internal/serve/forgestatus.go, flai/internal/serve/formula_schedule.go, flai/internal/serve/landsync.go, flai/internal/serve/kluster_checks.go, flai/internal/serve/forgemerge.go, flai/internal/serve/lane_rework_test.go, flai/internal/serve/curate_schedule_test.go, flai/internal/serve/components.go, flai/internal/serve/checks_test.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/claudecheck_test.go, flai/internal/serve/imagejob.go, flai/internal/serve/forge.go, flai/internal/serve/agents_restart.go, flai/internal/serve/formula_schedule_test.go, flai/internal/serve/below_test.go, flai/internal/serve/lane_land_test.go, flai/internal/serve/kluster_test.go, flai/internal/serve/merger_test.go, flai/internal/serve/lane_restart.go, flai/internal/serve/agents_test.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/imagejob_test.go, flai/internal/serve/checks_thread.go, flai/internal/serve/lane_land.go, flai/internal/serve/mcp_test.go, flai/internal/serve/forge_test.go, flai/internal/serve/assistanthost.go, flai/internal/serve/lane_restart_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_env.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/plan.go, flai/internal/serve/lane.go, flai/internal/serve/merger.go, flai/internal/serve/outdated_test.go, flai/internal/serve/projects_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/serve/plan_test.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/readyempty_test.go, flai/internal/serve/refused_thread.go, flai/internal/serve/requests_test.go, flai/internal/serve/requests.go, flai/internal/serve/resolvejob.go, flai/internal/serve/restart.go, flai/internal/serve/restart_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/role.go, flai/internal/serve/serve.go, flai/internal/serve/start.go, flai/internal/serve/start_test.go, flai/internal/serve/serve_test.go, flai/internal/serve/stream_test.go, flai/internal/serve/statejob_test.go, flai/internal/serve/stream.go, flai/internal/serve/suites_e2e_test.go, flai/internal/serve/tier_schedule_test.go, flai/internal/serve/upgrade_test.go, flai/internal/serve/stop.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/statejob.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/upgrade.go, flai/cmd/serve.go, flai/internal/check/hostchecks_external_test.go, system-flow.yaml, flai/domains.yaml, flai/internal/verify/select_test.go]
after: [T-4816]
---
# T-4817 serve uses the contract package alone, and takes the host methods from its caller

## Work

Criteria 2 to 5. It waits for T-4816, whose package it imports.

Point every file of `serve` that names `hostapi` at the contract package. The change is one import line and one word per use, so make it with one command and read the diff. `serve` also calls `MethodsFor`, `ImportMethods`, and `ExecRunner`, which are the handlers: take them as functions on `Options`, set by `flai/cmd/serve.go`. Where that is worse than the import, keep it as a listed exception with its reason.

`flai/internal/check/hostchecks_external_test.go` imports `hostapi` for its actions alone: point it at the contract package too, so that a change to a handler no longer reaches `check`.

Check that the paths of the `flaiover-flai` tier in `system-flow.yaml` still select the contract package, and widen them when they do not.

## Done when

- `go list -deps` on `./internal/serve` shows no handler, or the one exception.
- `serve` started with no methods set refuses to start and says so, which a test covers.
- The tests of `./internal/serve`, `./internal/hostapi`, `./internal/check`, `./internal/mcpserver`, and `./cmd` pass, those that need real git too, and so does the `flaiover-flai` tier.

## Notes

Added by planner-S-1120 on 2026-12-31, from reading the code. Nothing was compiled.

- **The handlers `serve` calls are `MethodsFor`, `ImportMethods`, and `WritesRunning`.** `ExecRunner` is named only in a comment of `mergequeue.go`. `upgrade.go` reads `WritesRunning`, the number of dashboard writes that run now, before it restarts flai serve on a new release. Take it as a function on `Options` too.
- **Refuse to start without `WritesRunning` as well.** If a missing function read as no writes, a restart would cut a write that runs. The test covers this.
- **Refuse only what is needed.** 21 test files build `Options`, most with a `NewClient` of their own that sets the methods. So `Run` needs the project's methods only when `NewClient` is not set, and the import methods only when `serve` is given folders to look in for imports. `TestTheDefaultClientCarriesTheStampAndTheReleaseKey` calls `defaultClient` with neither.
- **In this task the six test files that call `hostapi.Methods` keep doing so.** T-4844 takes it out of them, and out of `restart_test.go`.
- **Keep the guard on operator text.** `operator_text_test.go` reads `flai/internal/hostapi` by folder and does not look below it. Add the contract package to `opScanned`, or the text that moves is no longer checked and nothing fails.
- **Cover criterion 4 with a test.** `select_test.go` checks that the `flaiover-flai` tier runs for `flai/internal/hostapi/writes.go`. Check a file of the contract package there too.
- **S-1119 may land first.** Its forge and base packages then hold some of the files listed in this task's touches. Point those packages at the contract too, and take the moved files out of the touches.

Added by planner-E-0048 on 2027-01-02:

- **The `operator-text` tier has to select the contract package too.** Its paths in `system-flow.yaml` hold `flai/internal/hostapi/*.go`, where `*` stays within one folder. Write `flai/internal/hostapi/**/*.go` in its place, or a later change to the contract alone skips the guard on operator text before review. Check a file of the contract package for this tier in `select_test.go` as well.
