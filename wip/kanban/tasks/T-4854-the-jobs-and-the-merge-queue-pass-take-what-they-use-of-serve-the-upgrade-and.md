---
id: T-4854
type: task
nature: improvement
title: The jobs and the merge queue pass take what they use of serve, the upgrade, and the launcher through options of their own
status: backlog
parent: S-1127
owner: alex
created: 2026-12-31T14:53:35Z
updated: 2026-12-31T14:58:32Z
transitions: []
stream: S-1127
tags: [cli]
touches: [flai/internal/serve/autoresolve.go, flai/internal/serve/closeoutcontinue.go, flai/internal/serve/jobwait.go, flai/internal/serve/landsync.go, flai/internal/serve/lane.go, flai/internal/serve/lane_land.go, flai/internal/serve/lane_restart.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergestall.go, flai/internal/serve/resolvejob.go, flai/internal/serve/statejob.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/base.go, flai/internal/serve/merger.go, flai/internal/serve/serve.go, flai/internal/serve/upgrade.go, flai/internal/serve/base_test.go, flai/internal/serve/mergequeue_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/upgrade_test.go, flai/internal/serve/verifyjob_test.go]
after: [T-4830]
---
# T-4854 The jobs and the merge queue pass take what they use of serve, the upgrade, and the launcher through options of their own

## Work

Criteria 1 to 3, made ready inside `serve`. It waits for T-4830, which cuts what the jobs and the roles use of each other, and changes the same files.

The job files cannot leave `serve` while they name its `Options`, its drain, or a reading of its state. Cut each of these:

- **The options.** The verify pass, the merge queue pass, the lane's landing, and the reading of the verify record take the whole `Options` of `serve`. Give the jobs options of their own with only what they read, filled by `serve` in one place.
- **The upgrade.** The verify pass holds a `*jobDrain`, and the sync when main moves uses it through that pass. Give the jobs an interface with the three methods they call: `holding`, `begin`, and `end`, exported, so that `serve`'s type can meet it from another package. It counts the kluster pass's jobs as before.
- **The question whether a story's agent can start.** `StoryAgentCanRun` in `resolvejob.go` reads flai serve's status, the runs, and the harness. It asks the launcher and nothing of a job, so it goes to the launcher's package. `servesRoot` in `merger.go`, which the merger uses too, goes to the base. `serve` keeps a one-line `StoryAgentCanRun` in `base.go`, so `flai/cmd` stays as it is.
- **The image jobs.** The close-out in a container asks for one through the unexported `imageJobs` of `Options`. Use the interface S-1122 gives the launcher for them.
- **The kluster pass.** `klusterSkip` takes the pass's own options since S-1126. The jobs hold those, as `serve` filled them.

Move no source file.

## Done when

- No file this story moves names `serve`'s `Options` or `Dir`, `jobDrain`, or `imageJobRunner`.
- Tests cover jobs made with no drain, which start as today, a job that asks to start while the drain holds, which is held, and a close-out in a container with no image jobs given, which is refused as today.
- Tests cover `StoryAgentCanRun` while no flai serve runs, while the one that runs does not serve the project, and after the operator stopped the agent, each with today's words.
- The tests of `./internal/serve`, the launcher's package, and `./cmd` pass, those that need real git too. No assertion changed.

## Notes

Written by planner-S-1127 on 2026-12-31, from a scan of the names each file uses. Nothing was compiled. S-1119, S-1121, S-1122, and S-1126 land first and move some of these names, so scan again at the start.

- **What the jobs read of `Options` today:** `Host.Enabled`, `Host.Record`, `Logger`, `Now`, `Git`, `Docker`, `Workflow`, `Agent`, `Dir`, `WatchEvery`, `Version`, and the unexported `imageJobs`. Through `klusterSkip` they also hand on `Kluster` and `Checks`.
- **A nil drain.** The methods of `*jobDrain` accept a nil receiver, and tests make a pass with none. Calling a method on a nil interface panics, so have the constructor put one that holds nothing in its place.
- **`drainRelease` in `statejob.go`** takes the drain too, for the release the upgrade waits to ask for.
- **`Dir` is read in four places** of the job files, for the runs and for the status. Once `StoryAgentCanRun` and the merger's half of `mergestall.go` are out, one is left, in `verifyjob_container.go`, which asks whether the story's agent runs.
- **The thread of a stopped rebase goes below the launcher.** T-4845 of S-1121 moves `OpenRebaseStopped`, `RebaseStoppedText`, `AgentRefusedText`, the title, and the search for the open thread from `resolvejob.go` to `flai/internal/sendback`. The pull order puts S-1121 first, but `after` does not. If it has not landed, move them in this task, as T-4845 says. Until then `flai/cmd/accept.go` and `flai/cmd/accept_stop.go` call them through `serve`, so add both to the touches of this task and the story, with `flai/internal/sendback/sendback.go`, its test, and `operator_text_test.go`.
- **`isUncontinued` goes with that thread.** It is in `closeoutcontinue.go`, but the launcher's `agents_restart.go` calls it, and the launcher is below the jobs. T-4845 does not name it. If no earlier story has moved it, move it here to `flai/internal/sendback`, with `uncontinuedSays` and `uncontinuedText`, whose words it recognises. `uncontinuedText` is a method on the job's `branchRebase`, so make it a function that takes what it words. Add the files to the touches then too.
- **If S-1126 is dropped,** the jobs take `klusterSkip`, `readKlusterTried`, `checksFailureTitle`, and `klusterFailureTitle` as functions in their options. This task then also moves `exitCodeOf` and `terminateThenKill` to the base and `containerImageAsked` to the launcher, which S-1126 would have done.
