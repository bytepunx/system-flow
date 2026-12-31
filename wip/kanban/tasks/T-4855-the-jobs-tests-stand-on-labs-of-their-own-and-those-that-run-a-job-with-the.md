---
id: T-4855
type: task
nature: improvement
title: The jobs' tests stand on labs of their own, and those that run a job with the merger, the upgrade, or the launcher stay with serve
status: backlog
parent: S-1127
owner: alex
created: 2026-12-31T14:53:55Z
updated: 2026-12-31T14:54:11Z
transitions: []
stream: S-1127
tags: [cli]
touches: [flai/internal/serve/autoresolve_test.go, flai/internal/serve/closeoutcontinue_test.go, flai/internal/serve/jobwait_test.go, flai/internal/serve/jobwatch_test.go, flai/internal/serve/landrebase_test.go, flai/internal/serve/landsync_test.go, flai/internal/serve/landsync_edits_test.go, flai/internal/serve/lane_test.go, flai/internal/serve/lane_land_test.go, flai/internal/serve/mergequeue_test.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob_test.go, flai/internal/serve/suites_e2e_test.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/jobs_test.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/assistantwatch_test.go, flai/internal/serve/base_test.go, flai/internal/serve/imagecheck_test.go, flai/internal/serve/imagejob_test.go, flai/internal/serve/launcher_test.go, flai/internal/serve/merger_test.go, flai/internal/serve/upgrade_test.go, flai/internal/serve/upgradewatch_test.go]
after: [T-4854]
---
# T-4855 The jobs' tests stand on labs of their own, and those that run a job with the merger, the upgrade, or the launcher stay with serve

## Work

Criterion 3, made ready inside `serve`. It waits for T-4854, since the labs set the jobs' options, and changes the same test files.

The jobs already have two labs of their own, `verifyLab` in `verifyjob_test.go` and the merge queue's in `mergequeue_test.go`. Most of the tests stand on them alone. Sort the rest:

- **Tests that run a job and nothing above it** move. Where one needs an answer of the merger's or of an image job, its lab gives it through the options T-4830 and T-4854 made.
- **Tests that run a job together with the merger's watch, the upgrade, or a launcher** check that the parts work together. Leave them in `serve`, which wires the parts, over a small lab in a new file, `jobs_test.go`, that makes the passes as `serve` does.
- **Tests of the merger's watch alone** go to `merger_test.go`.
- **Helpers that files on both sides use** go to the package of test helpers S-1119 makes, where they name no type of the jobs. Otherwise each side keeps its own copy, because Go refuses the import cycle.

Move no source file.

## Done when

- No test file this story moves names a declaration of the merger, the upgrade, or the image jobs, or a helper of a test file that stays, but for the shared test helpers.
- No test file that stays reads an unexported field of a pass or a job.
- The narrative lists each test function that changed file, from which to which, and the count in `serve` is the same before and after.
- `go vet ./internal/serve` and the package's tests pass, those that need real git too. No assertion changed.

## Notes

Written by planner-S-1127 on 2026-12-31, from a scan of the names each file uses. Nothing was compiled. S-1121, S-1122, and S-1126 divide some of these tests first, so scan again at the start.

- **The size.** The test files of the jobs hold 229 of the 1,236 test functions `serve` had on 2026-12-31. The first four groups below are the 16 that make another part.
- **The merger's watch alone:** the first four tests of `mergestall_test.go`, up to `TestMergeStallIsNotABlockLeftOpenForTheOperator`.
- **A job with the merger's watch:** five more in `mergestall_test.go`, `TestAuthstarTwoStoriesInReviewAddingAtTheSamePlace` in `landrebase_test.go`, and `TestARebaseAndResolveOfAStoryInReviewIsContinuedOnceItsMergeIsApproved` in `resolvejob_test.go`.
- **A job with a launcher:** `TestCloseOutContinuesTheRebaseTheAgentSettled` and `TestAgentFallbackRebaseWaitsForTheStorysAgentHeldUntilItsCloseOutPasses`. The launcher is below the jobs, so these may move if its constructor is exported. Others read the open threads of a send-back or a stopped rebase with the launcher's `acceptSentBackThreads` and `rebaseStoppedThreads`.
- **A job with the upgrade or the image jobs:** `TestAnUpgradeWaitsForTheCloseOutAndHoldsTheRequestsMeanwhile` uses `newUpgradeLab` and checks the upgrade, so it can go to `upgrade_test.go`. Two close-out tests in `verifyjob_test.go` make an image job runner.
- **The kluster pass:** 12 tests, in `statejob_test.go`, `lane_land_test.go`, `jobwait_test.go`, and `suites_e2e_test.go`, drive it through the round T-4853 of S-1126 offers. They move, since the jobs import that package.
- **Helpers used from outside:** `sameLines` by the assistant's and the upgrade's watches, `writeIn` by the upgrade's, `statesFlow` by the restarts, and `imageDocker`, `sandboxConfig`, and `noContainer` by the image jobs and the image check. `suites_e2e_test.go` uses `buildFlai` of `gateway_test.go`, which S-1122 moves.
- **`rebaseMergeOff`,** which 11 of the 12 tests of `closeoutcontinue_test.go` use through their lab, is the merger's words for its host action being off. Have the lab give the words itself.
