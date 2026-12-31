---
id: T-4853
type: task
nature: improvement
title: The kluster pass and the checks runs take what they use of serve, the lane, and the upgrade through their own options, and their tests stand on a lab of their own
status: backlog
parent: S-1126
owner: alex
created: 2026-12-31T14:43:22Z
updated: 2026-12-31T14:43:31Z
transitions: []
stream: S-1126
tags: [cli]
touches: [flai/internal/serve/kluster.go, flai/internal/serve/kluster_awaited.go, flai/internal/serve/kluster_checks.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_tried.go, flai/internal/serve/checks.go, flai/internal/serve/checks_thread.go, flai/internal/serve/base.go, flai/internal/serve/serve.go, flai/internal/serve/upgrade.go, flai/internal/serve/lane_land.go, flai/internal/serve/statejob.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/checks_test.go, flai/internal/serve/checks_thread_test.go, flai/internal/serve/kluster_test.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/base_test.go, flai/internal/serve/imagejob_test.go, flai/internal/serve/launcher_test.go, flai/internal/serve/statejob_test.go, flai/internal/serve/suites_e2e_test.go, flai/internal/serve/upgrade_test.go, flai/internal/serve/verifyjob_test.go]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 25
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 4
          output: 37
          cache_read: 229330
          cache_write: 28862
          cost: 0.3314
---
# T-4853 The kluster pass and the checks runs take what they use of serve, the lane, and the upgrade through their own options, and their tests stand on a lab of their own

## Work

Criteria 1 to 3, made ready inside `serve`. It waits for nothing. T-4828 then only moves files.

The kluster files cannot leave `serve` while they name what stays there. Cut each of these:

- **The options.** The pass, `klusterSkip`, and the readings in `kluster_checks.go` take the whole `Options` of `serve`. Give the pass options of its own with only what it reads, filled by `serve` in one place.
- **The lane.** `sendBack` in `kluster.go` calls `laneOf`, `laneStep`, and `laneSentBack`, which withdraws an approval. Pass in one function that is told of the send-back and decides whether the state was the lane.
- **The upgrade.** The pass holds a `*jobDrain`. Give it an interface with the four methods it calls: `holding`, `beginKluster`, `beginAwaited`, and `endKluster`, exported so that `serve`'s type meets it.
- **The state folder.** Three methods on `Dir` in `checks_thread.go` become functions over the base's `Dir`.
- **What the jobs also use.** `exitCodeOf`, `terminateThenKill`, and `envValue` go to the base. `containerImageAsked` goes to the launcher, beside `containerImageJudged`, which it calls: a close-out in a container uses it as the checks do.

Then divide the tests. Some of the kluster and checks tests stand on a lab of the jobs, the roles, or the upgrade. Give those that check this code a lab of their own. One that checks another part goes to that part's test file.

Move no source file.

## Done when

- No file this story moves names `serve`'s `Options` or `Dir`, `jobDrain`, `imageJobRunner`, or a function of a lane, job, or role file.
- No test file this story moves names a declaration of a test file that stays, but for the shared test helpers.
- Tests cover a send-back out of the lane, which withdraws the approval and is journalled once, a send-back from another state, which does neither, and a container check with no image jobs given, which is refused as today.
- The narrative lists each test function that changed file, and the count in `serve` is the same before and after, but for tests added for the line above.
- The tests of `./internal/serve` pass, those that need real git too. No assertion changed.

## Notes

Written by planner-S-1126 on 2026-12-31, from a scan of the names each file uses. Nothing was compiled. S-1119 and S-1122 land first and move some of these names, so scan again at the start.

- **What the pass reads of `Options`:** `Host.Enabled`, `Host.Kluster`, `Host.Record`, `Logger`, `Now`, `Git`, `Docker`, `Workflow`, `Kluster`, `Agent`, `Checks`, and the unexported `imageJobs`. T-4846 of S-1122 makes the image jobs an interface of the launcher's; use that one.
- **Already below both by then:** `openRepo`, `gitOf`, `dockerOf`, `short`, `mainCheckout`, `forgeAuthor`, `sendBackBy`, and `carriedActions` go to the base in S-1119. `readyEmptyAuthor` goes there in S-1122. `baselineFlow`, `lockFile`, and `openTitled` are plain helpers to look for there too.
- **The checks thread.** T-4822 of S-1122 turns its four methods on the launcher into functions. The launcher's look calls it, so `serve` passes it in, and its place in the order of the look stays.
- **The agent's restart.** `agents_restart.go` reads `klusterTriedNamespaces`, `readKlusterTried`, and `klusterKept`. T-4822 of S-1122 has the pass give its send-backs through a function, so the launcher needs nothing here.
- **Tests on another part's lab:**
  - Seven in `checks_test.go`, on a check that runs in a container, use `newContainerLab` or `newVerifyLab` of `verifyjob_test.go`.
  - All nine in `checks_thread_test.go` use `newReadyEmptyLab` of `readyempty_test.go`.
  - `TestAnUpgradeWaitsForTheDeployAStateJobWaitsOnWhichRuns` in `kluster_test.go` uses `newUpgradeLab`, and checks the upgrade. It can go to `upgrade_test.go`.
- **Tests that read the pass from outside.** `klusterOn` and `klusterRound` in `statejob_test.go`, `newSuitesE2EProject`, and `klusterSendBack`, today in `agents_test.go`, make a pass and call its `look` and `drain`. Two state job tests set `kp.o.Git`. Offer them one exported round, or `serve`'s tests cannot drive the pass once it is moved.
