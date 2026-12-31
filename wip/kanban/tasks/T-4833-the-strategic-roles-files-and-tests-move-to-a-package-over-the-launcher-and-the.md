---
id: T-4833
type: task
nature: improvement
title: The strategic roles' files and tests move to a package over the launcher and the jobs
status: backlog
parent: S-1128
owner: agent
created: 2026-12-31T13:03:40Z
updated: 2026-12-31T15:12:12Z
transitions: []
stream: S-1128
tags: [cli]
touches: [flai/internal/serve/analysis_schedule.go, flai/internal/serve/analysis_schedule_test.go, flai/internal/serve/analyze.go, flai/internal/serve/analyze_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/assistanthost.go, flai/internal/serve/assistanthost_test.go, flai/internal/serve/assistantwatch.go, flai/internal/serve/assistantwatch_test.go, flai/internal/serve/builtin_triggers_test.go, flai/internal/serve/confirm.go, flai/internal/serve/confirm_test.go, flai/internal/serve/curate.go, flai/internal/serve/curate_schedule.go, flai/internal/serve/curate_schedule_test.go, flai/internal/serve/curate_test.go, flai/internal/serve/formula_schedule.go, flai/internal/serve/formula_schedule_test.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_confirm_test.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/orchestrate_hold_test.go, flai/internal/serve/orchestrate_quiet_test.go, flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/orchestrate_timeout.go, flai/internal/serve/orchestrate_timeout_test.go, flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/internal/serve/plancandidates.go, flai/internal/serve/plancandidates_test.go, flai/internal/serve/planner_triggers_test.go, flai/internal/serve/readyempty.go, flai/internal/serve/readyempty_test.go, flai/internal/serve/refused_thread.go, flai/internal/serve/refused_thread_test.go, flai/internal/serve/replan.go, flai/internal/serve/replan_test.go, flai/internal/serve/role.go, flai/internal/serve/role_events.go, flai/internal/serve/role_events_test.go, flai/internal/serve/role_schedule.go, flai/internal/serve/role_schedule_test.go, flai/internal/serve/role_test.go, flai/internal/serve/serve.go, flai/internal/serve/starved.go, flai/internal/serve/starved_test.go, flai/domains.yaml, flai/internal/serve/base.go, flai/internal/serve/base_test.go, flai/internal/serve/jobs_test.go, flai/internal/serve/launcher_test.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/serve_test.go]
after: [T-4857]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 11
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 1
          cache_read: 58105
          cache_write: 3085
          cost: 0.0784
---
# T-4833 The strategic roles' files and tests move to a package over the launcher and the jobs

## Work

Criteria 1, 3, and 5. It waits for T-4857, so that this is a move.

Move the roles' files and tests with `git mv`, and export what `serve` and the commands call. The commands call the roles through one line each in `serve`'s `base.go`, which T-4856 wrote: point those lines at the package.

The role files on disk, the built-in triggers, and the start prompts do not change.

## Done when

- `go list -deps` on the package does not show `serve`.
- The narrative holds the count of test functions before and after, and the two are equal.
- The tests of `./internal/serve`, the new package, `./internal/mcpserver`, and `./cmd` pass, those that need real git too.

## Notes

Added by planner-S-1128 on 2026-12-31, from a scan of the names each file uses. Nothing was compiled. The Work was changed as TH-1817 approved.

- **What it waits for.** T-4856 and T-4857 come before this task. They cut the options and sort the tests, so that this is a move.
- **What `serve` starts.** `serve.go` makes eleven parts of the roles': the replanner, the orchestrator, the role events, the schedulers of the analysis, the curation, the roles, and the formulas, the confirmer, the merger's watch, and the assistant's host and watch. It also gives the launcher's look three functions, and waits on `orch.wake` and `roleStarts.wake`. Export the constructors, the looks, and the two channels.
- **The operator text guard.** `operator_text_test.go` parses the folders its `opScanned` lists, and would pass over text that leaves `flai/internal/serve` with nothing failing. Add the new package. No entry of `notForTheOperator` names a role's function.
- **Log lines keep `component: serve`,** the journal keeps its methods such as `serve.role`, and no file under flai serve's state folder or `.flai-cache` changes its name.
- **The count to compare.** `serve` had 1,236 test functions on 2026-12-31, 290 of them in the roles' test files. Count again at the start, since the stories ahead change the number.
