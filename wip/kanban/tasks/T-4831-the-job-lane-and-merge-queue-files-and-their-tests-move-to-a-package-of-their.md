---
id: T-4831
type: task
nature: improvement
title: The job, lane, and merge queue files and their tests move to a package of their own
status: backlog
parent: S-1127
owner: agent
created: 2026-12-31T13:03:31Z
updated: 2026-12-31T14:58:16Z
transitions: []
stream: S-1127
tags: [cli]
touches: [flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/jobwait.go, flai/internal/serve/jobwait_test.go, flai/internal/serve/jobwatch.go, flai/internal/serve/jobwatch_test.go, flai/internal/serve/landrebase_test.go, flai/internal/serve/landsync.go, flai/internal/serve/landsync_test.go, flai/internal/serve/lane.go, flai/internal/serve/lane_land.go, flai/internal/serve/lane_land_test.go, flai/internal/serve/lane_restart.go, flai/internal/serve/lane_restart_test.go, flai/internal/serve/lane_rework_test.go, flai/internal/serve/lane_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/serve.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_flai_test.go, flai/internal/serve/statejob_test.go, flai/internal/serve/suites_e2e_test.go, flai/internal/serve/upgrade.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob_test.go, flai/domains.yaml, flai/internal/serve/closeoutcontinue.go, flai/internal/serve/closeoutcontinue_test.go, flai/internal/serve/landsync_edits.go, flai/internal/serve/landsync_edits_test.go, flai/internal/serve/mergestall.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/assistantwatch.go, flai/internal/serve/base.go, flai/internal/serve/jobs_test.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_test.go]
after: [T-4830, T-4855]
---
# T-4831 The job, lane, and merge queue files and their tests move to a package of their own

## Work

Criteria 1, 3, 4, and 5. Its place in the plan: after no job file names a role.

Move the files and their tests with `git mv`, export the interface the first task settled, and point `serve`, the roles, the upgrade, and the restart at the package. Job files on disk keep their paths and their fields, since a job an older flai serve wrote is read after an upgrade.

A test that follows a story from the lane to its landing through `serve`'s look stays in `serve`, as the boundary test. The rest moves.

## Done when

- `go list -deps` on the package shows neither `serve` nor a role.
- The narrative holds the count of test functions before and after, equal but for the boundary test.
- The boundary test covers a story landed, one sent back on a failed suite, one whose rebase conflicts, and a job interrupted by a restart and asked again once.
- The tests of `./internal/serve`, the new package, `./internal/mcpserver`, and `./cmd` pass, those that need real git too.

## Notes

Added by planner-S-1127 on 2026-12-31, from a scan of the names each file uses. Nothing was compiled.

- **What it waits for.** T-4854 and T-4855 come between T-4830 and this task. They cut the options and sort the tests, so that this is a move.
- **Three more files move than the plan first named,** with their tests: `closeoutcontinue.go` and `landsync_edits.go`, and `mergestall.go` once T-4830 has taken the merger's half out. S-1102 added all three on 2026-12-31.
- **Two files are not the jobs'.** `requests.go` keeps the records of the dashboard's detached host writes, a method on `serve`'s `Dir` that `flai/cmd/serve_actions.go` hands to the host API. It holds no close-out request. The test in `review_wait_test.go` runs the launcher and the orchestrator's acceptance, and no job.
- **What starts them.** `serve.go` makes four passes: the verify pass, the sync when main moves, the job watch, and the merge queue pass. It sets the dashboard's `notify` on two of them.
- **The operator text guard.** `operator_text_test.go` parses the folders its `opScanned` lists, and would pass over text that leaves `flai/internal/serve` with nothing failing. Add the new package, and rename four entries of `notForTheOperator`: `resolveJob.conflictText`, `resolveJob.stepText`, `branchRebase.mergerText`, and `stateJob.threadText`.
- **The commands stay as they are.** `flai/cmd` names nothing of the jobs once S-1121 has moved the thread of a stopped rebase to `sendback` and T-4854 has put `StoryAgentCanRun` with the launcher.
- **Log lines keep `component: serve`,** and no file under `.flai-cache` changes its name.
- **The count to compare.** `serve` had 1,236 test functions on 2026-12-31, 229 of them in the jobs' test files. Count again at the start, since the stories ahead change the number.
