---
id: T-4814
type: task
nature: improvement
title: The forge pass, its merge requests, and the kept pull request status move to a package that serve starts
status: backlog
parent: S-1119
owner: agent
created: 2026-12-31T13:01:24Z
updated: 2027-01-02T10:11:43Z
transitions: []
stream: S-1119
tags: [cli]
touches: [flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flai/internal/serve/forgemerge.go, flai/internal/serve/forgemerge_test.go, flai/internal/serve/forgestatus.go, flai/internal/serve/forgestatus_test.go, flai/internal/serve/serve.go, flai/internal/serve/serve_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/base_test.go, flai/internal/serve/flow_test.go, flai/internal/serve/outdated_test.go, flai/internal/serve/agents_test.go, flai/internal/hostapi/reads.go, flai/cmd/forge.go, flai/cmd/accept_remote.go, flai/cmd/accept_remote_test.go, flai/cmd/root.go, flai/cmd/serve.go, flai/domains.yaml, flai/internal/serve/quoted_output_test.go, flai/internal/serve/forgepass/forge.go, flai/internal/serve/forgepass/forge_test.go, flai/internal/serve/forgepass/forgemerge.go, flai/internal/serve/forgepass/forgemerge_test.go, flai/internal/serve/forgepass/forgestatus.go, flai/internal/serve/forgepass/forgestatus_test.go, flai/internal/serve/servetest/servetest.go, system-flow.yaml, flai/internal/verify/select_test.go]
after: [T-4813]
---
# T-4814 The forge pass, its merge requests, and the kept pull request status move to a package that serve starts

## Work

Criteria 2 to 5. It waits for T-4813, whose base package the forge pass imports.

Move the three files and their tests with `git mv`. Give the pass its own options, with only what it reads. What it uses of the launcher and the roles, by the planner's reading `kept`, `kind`, `asked`, `withActions`, `exists`, `pick`, `carriedActions`, `updated`, and `leftReview`, goes to the base when it is a plain helper, and is passed in as a function when it is a decision of another part.

Test helpers both packages use, such as `runGit`, go to a small package of test helpers that only tests import. Later splits use it too.

Point `flai/cmd/forge.go` and `flai/cmd/accept_remote.go` at the new package. Add the boundary test in `serve`.

## Done when

- The forge pass's tests pass in the new package without building `serve`, which `go list -deps` on the package shows.
- The narrative holds the count of test functions in `serve` and the two new packages, before and after, and the two are equal but for the new boundary test.
- The boundary test covers a pass that pushes, one the `forge` host action has off, and one refused for a missing token, each with its journal line.
- The tests of `./internal/serve`, `./cmd`, and `./internal/mcpserver` pass, those that need real git too.

## Notes

Added by planner-S-1119 on 2026-12-31:

- **What really crosses.** Of the nine names in the Work, only `withActions`, `exists`, and `carriedActions` are uses of the rest of `serve`, and all three are plain helpers for the base. The other six are the forge files' own variables, parameters, and one method. So no decision of another part needs passing in.
- **What the pass reads of the options.** `Host.Enabled`, `Host.Record`, `Logger`, `Now`, `Git`, `Workflow`, `ForgeToken`, and `NewForge`, and of the entry its key and root.
- **The launcher reads the forge's send-back.** `agents_restart.go` calls `OpenSendBack`, `openThread`, and `sendBackReason`. Put the three, with `forgeName`, in the base. Then `serve` holds only the call that starts the pass, as criterion 2 says, and the launcher S-1122 moves does not import the forge package.
- **The operator text guard.** `operator_text_test.go` parses the folders its `opScanned` lists, and `flai/internal/serve` is one. Add both new packages, or the forge's refusals and threads leave the guard with nothing failing. Show that it still reads them: a command for the operator with no action beside it, put for a moment in a moved file, fails the test.
- **More callers than the Work names.** `flai/cmd/root.go` names `NewForge`, `RequestMerge`, and `MergeWait`, `flai/cmd/serve.go` names `ForgeToken`, and `accept_remote_test.go` names most of the merge's types. Two comments in `flai/internal/hostapi/reads.go` name `serve.ForgeState` and `serve.ForgeStatePath`.
- **Test helpers, both ways.** Tests that stay in `serve` use `runGit`, `carriedActs`, `turnOnWant`, and `projectLint` from the forge's tests. The forge's tests use `waitFor` from `agents_test.go`, `syncBuffer` from `outdated_test.go`, and `renamedFlow` with `renamedWorkflow` from `flow_test.go`. `waitFor` alone has over 40 files of users, so keep one-line wrappers in `base_test.go` rather than edit each.
- **Log lines keep `component: serve`.** The moved files write it in words, so it stays as it is.
- **The count to compare.** `serve` had 1,197 test functions on 2026-12-31, 34 of them in the three forge test files. Count again at the start, since other stories land first.

Added by planner-E-0048 on 2027-01-02:

- **The paths are `flai/internal/serve/forgepass` and `flai/internal/serve/servetest`,** the second for the shared test helpers, as `code-domains.md` says.
- **One more test file drives the pass.** `quoted_output_test.go`, new since the plan, checks how several parts quote a program's words. Its `TestAFailedPushQuotesWordsTheLintRefuses` is the forge pass's and moves with it. The others stay.
- **No exception for the acceptance.** `delivery` may not import `serve`. So `flai/cmd` keeps calling the merge on the forge here, and hands it to the acceptance once S-1121 has moved that.
- **The `operator-text` tier has to select the moved files,** as the orchestrator asked on TH-1803. That tier runs the operator text guard before review. Its paths in `system-flow.yaml` hold `flai/internal/serve/*.go`, where `*` stays within one folder. So a later change to a file under `forgepass` or `base` alone would skip the guard, with nothing failing.
  - Write `flai/internal/serve/**/*.go` in its place. It covers `serve` itself and every package below it, those of the later splits too. It also selects `servetest`, whose text is not for the operator. That costs a few seconds and hides nothing.
  - Add `flai/internal/serve/forgepass/forge.go` and `flai/internal/serve/base/base.go` to the files that must select the tier, in `TestRepositoryCloseOutRunsTheOperatorTextGuardWhenAFileItReadsChanges` of `flai/internal/verify/select_test.go`. Keep the case for `flai/internal/serve/serve.go`.

Added by planner-S-1119 on 2027-01-02, from reading the code. Nothing was compiled:

- **The test that moves out of `quoted_output_test.go` takes helpers with it.** `TestAFailedPushQuotesWordsTheLintRefuses` uses `lintProject`, `quotes`, and `unlintable`, which that file defines and its other tests use too. They belong in `servetest`, beside `projectLint`, which `lintProject` reads.
- **The guard still passes on the moved files as they are.** It reads one package at a time, so it does not know `base.WithActions` for the helper that carries actions. The pass calls it in three places in `forgemerge.go`, and none of their texts names a command the guard reports. If it reports one all the same, teach the guard to read the base with the package. Add no entry to `notForTheOperator`. T-4823 in S-1122 has it read all packages under `serve` together.
