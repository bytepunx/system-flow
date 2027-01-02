---
id: T-4968
type: task
nature: improvement
title: What the roles and the jobs use of each other goes to the base, or serve passes it in
status: backlog
parent: S-1128
owner: agent
created: 2027-01-02T09:30:03Z
updated: 2027-01-02T09:49:38Z
transitions: []
stream: S-1128
tags: [cli]
touches: [flai/internal/serve/autoresolve.go, flai/internal/serve/checks.go, flai/internal/serve/formula_schedule.go, flai/internal/serve/jobwait.go, flai/internal/serve/jobwatch.go, flai/internal/serve/landsync.go, flai/internal/serve/lane_land.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergestall.go, flai/internal/serve/resolvejob.go, flai/internal/serve/verifyjob.go, flai/internal/serve/merger.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_timeout.go, flai/internal/serve/role.go, flai/internal/serve/assistant.go, flai/internal/serve/assistantwatch.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/base.go, flai/internal/serve/serve.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/merger_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/kluster.go, flai/internal/serve/replan.go, flai/internal/serve/replan_test.go, flai/internal/serve/closeoutcontinue_test.go]
---
# T-4968 What the roles and the jobs use of each other goes to the base, or serve passes it in

## Work

Criteria 1 and 2, made ready inside `serve`. It waits for nothing in this story.

The jobs, the merge queue pass, and the kluster pass stay in `serve`, and the roles leave. So no role file may name a declaration of theirs. By the count of 2026-12-31 the roles use 12 names of the jobs and one of the kluster pass, and the jobs use 15 of the roles'. `code-domains.md` lists them. Sort each:

- **Plain helpers go to the base:** `timeoutText`, `servesRoot`, `hostActionOff`, `acceptEnv`, `lastLines`, `exitCodeOf`, and the words `jobStarted` and `jobEnded`.
- **What a role asks of a job, `serve` passes in as a function.** The merger asks for a rebase to go on, which `askRebaseContinuation` writes with six names of the jobs. Put that function with the jobs, beside `askBehind` in `autoresolve.go`. The orchestrator asks whether the queue batches: `queueBatches` is one call of `mergequeue.Batches`, so put it with the merge queue pass.
- **What a job asks of the merger stays three questions,** which `serve` answers from the roles: whether it can run, why a story's rebase merge has stalled, and why its agent cannot be started.
- **`mergestall.go` holds both sides.** `mergeStalled`, `unsettledFiles`, `mergerOut`, and the watch's `lookStalled` are the merger's, and go to `merger.go`. `handStalled`, `takeStop`, `putConflictsBack`, `removeIn`, and `abortStalled` are the rebase job's, and stay. Both use `storyWaits`, which goes to the base.

Move no other file.

## Done when

- No role file names a declaration of a job, the merge queue pass, or the kluster pass, and none of those names one of a role's file.
- A comment on each function passed in says what it answers.
- Tests cover a job with no merger set, which behaves as one whose merger cannot run, and the merger with no job to ask, which says so and does not panic. They also cover a merger that cannot run because its host action is off.
- The tests of `./internal/serve` pass, those that need real git too. No assertion changed.

## Notes

- This is T-4830 of S-1127, which TH-1826 dropped, for the one split that still needs it. T-4854 and T-4855 of the same story are not needed, since the jobs stay.
- S-1119 and S-1122 land first. S-1119 moves `withActions` to the base, and S-1122 may have moved `hostActionOff`. Scan again at the start.
- Nothing was compiled to find these names.

Added by planner-S-1128 on 2027-01-02, from another scan of the names each file uses. Nothing was compiled:

- **The kluster pass uses one name of the roles' too.** `kluster.go` calls `news` of `replan.go`, which gives the changes a pass has not seen yet. The replanner and the curator's schedule call it as well. Move it to the base with `noticeKey`, which it calls, and move its test, `TestChangesAndEditsAreNewsOnce` of `replan_test.go`, with it.
- **One job's test names the merger's words.** The lab of `closeoutcontinue_test.go` stubs a merger that cannot run, and gives `rebaseMergeOff` as the reason. Since `serve` passes that answer in after this task, the stub can give words of its own.
