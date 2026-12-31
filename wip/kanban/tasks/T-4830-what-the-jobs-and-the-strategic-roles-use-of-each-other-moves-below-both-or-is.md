---
id: T-4830
type: task
nature: improvement
title: What the jobs and the strategic roles use of each other moves below both or is passed in
status: backlog
parent: S-1127
owner: agent
created: 2026-12-31T13:03:30Z
updated: 2026-12-31T14:58:15Z
transitions: []
stream: S-1127
tags: [cli]
touches: [flai/internal/serve/mergequeue.go, flai/internal/serve/lane.go, flai/internal/serve/verifyjob.go, flai/internal/serve/statejob.go, flai/internal/serve/resolvejob.go, flai/internal/serve/autoresolve.go, flai/internal/serve/jobwatch.go, flai/internal/serve/merger.go, flai/internal/serve/orchestrate.go, flai/internal/serve/upgrade.go, flai/internal/serve/serve.go, flai/domains.yaml, flai/internal/serve/base.go, flai/internal/serve/formula_schedule.go, flai/internal/serve/jobwait.go, flai/internal/serve/landsync.go, flai/internal/serve/mergestall.go, flai/internal/serve/orchestrate_timeout.go, flai/internal/serve/role.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/resolvejob_test.go]
---
# T-4830 What the jobs and the strategic roles use of each other moves below both or is passed in

## Work

Criterion 2, made ready inside `serve`. It waits for nothing.

The job files use `queueBatches`, `timeoutText`, `servesRoot`, `hostActionOff`, `withActions`, `MergerCanRun`, and `moved` of the roles' files, by the planner's reading. The roles use about ten names of the jobs. Move each plain helper to the base. Pass in each decision of a role's, such as whether the merger can run and what starts it, as a function `serve` sets. What the roles, the upgrade, and the restart call of the jobs stays, as the interface the jobs offer. Move no file of the jobs yet.

## Done when

- No job file names a function of a role's file, and a comment on the jobs' options says what each function passed in answers.
- A job with no merger set behaves as one whose merger cannot run, which a test covers.
- The tests of `./internal/serve` pass unchanged, those that need real git too.

## Notes

Added by planner-S-1127 on 2026-12-31, from a scan of the names each file uses. Nothing was compiled.

- **`mergestall.go` holds both sides.** S-1102 added it on 2026-12-31. `mergeStalled`, `unsettledFiles`, `mergerOut`, and the watch's `lookStalled` are the merger's, and go to `merger.go`. `handStalled`, `takeStop`, `putConflictsBack`, `removeIn`, and `abortStalled` are the rebase job's, and stay in the file, which moves. Both use `storyWaits`, which goes to the base.
- **What the job asks of the merger is three questions:** whether it can run, why a story's rebase merge has stalled, and why its agent cannot be started. The pass has a field for the first already, `mergerCan`. With none set, today's `handStalled` answers that nothing has stalled. Keep that.
- **`askRebaseContinuation` in `merger.go` belongs to the jobs.** It writes the request for a rebase and resolve, and uses six of their names. Put it beside `askBehind` in `autoresolve.go`, as what the jobs offer the merger.
- **`queueBatches` in `orchestrate.go` is one call of `mergequeue.Batches`,** which three job files make. Put it with the merge queue pass. The orchestrator calls it there.
- **For the base:** `timeoutText`, `servesRoot`, and `hostActionOff`. Also `acceptEnv` and `lastLines` of `mergequeue.go`, which the schedules of formulas and test tiers use. S-1119 moves `withActions` there, and S-1122 may have moved `hostActionOff`.
- **`moved` crosses nothing.** In `statejob.go` it is a field of the job's own.
- **What the roles then use of the jobs:** the merger asks for the continuation, the orchestrator asks whether the queue batches, and the assistant's watch uses the two words `jobStarted` and `jobEnded`.
