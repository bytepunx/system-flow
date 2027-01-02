---
id: T-4818
type: task
nature: improvement
title: The logic of an acceptance moves from cmd to a package that a command calls
status: backlog
parent: S-1121
owner: agent
created: 2026-12-31T13:02:02Z
updated: 2027-01-02T10:14:49Z
transitions: []
stream: S-1121
tags: [cli]
touches: [flai/cmd/accept.go, flai/cmd/accept_batch_dirty.go, flai/cmd/accept_install.go, flai/cmd/accept_markdown.go, flai/cmd/accept_merger.go, flai/cmd/accept_overlap.go, flai/cmd/accept_refusal.go, flai/cmd/accept_remote.go, flai/cmd/accept_resolve.go, flai/cmd/accept_stop.go, flai/cmd/branch.go, flai/cmd/move.go, flai/cmd/queue.go, flai/cmd/accept_approve_test.go, flai/cmd/accept_batch_dirty_test.go, flai/cmd/accept_conflict_test.go, flai/cmd/accept_fix_test.go, flai/cmd/accept_markdown_test.go, flai/cmd/accept_orchestrator_test.go, flai/cmd/accept_overlap_test.go, flai/cmd/accept_remote_test.go, flai/cmd/accept_test.go, flai/internal/serve/operator_text_test.go, flai/domains.yaml, flai/internal/accept/accept.go, system-flow.yaml, flai/internal/verify/select_test.go, flai/cmd/accept_agreement_test.go]
after: [T-4845]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 15
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 6
          output: 36
          cache_read: 225770
          cache_write: 48003
          cost: 0.3514
---
# T-4818 The logic of an acceptance moves from cmd to a package that a command calls

## Work

Criteria 1 and 2. It waits for T-4845, which moves what the acceptance shares with other parts below them.

Make the package at the path `code-domains.md` names. Move into it the functions of `accept.go` and its neighbours that decide or write: the gate, the approval and the queue's place, the commit of the shared files, the merge, the archive, the send-back, the follow-up of the epic, and the messages to the other stories. 24 functions of `accept.go` are methods on `app`. Give the package a value of its own with what they read of it: git, docker, the configuration, the clock, and a logger.

The package returns what happened as data, with typed refusals. A refusal carries its own words, as in flai's other packages. `cmd` prints the outcome and gives the exit codes and `--json`.

`flai move` to done and `flai queue` use the acceptance too: point them at the package.

## Done when

- The package imports neither Cobra nor `cmd`, which `go list -deps` shows.
- The tests of `cmd` pass, those that need real git too. They are the proof that behaviour is unchanged. Nine test files call functions that move. Only those calls change, and no assertion.

## Notes

Added by planner-S-1121 on 2026-12-31, from a scan of the names each file uses. Nothing was compiled. TH-1810 approved the changes to the Work and Done when.

- **The merge is in `branch.go`.** `mergeStoryBranch`, `refuseConflictMarkers`, and `syncStoryBranch` rebase and fast-forward the story's branch. Only the acceptance calls `mergeStoryBranch`, so all three move.
- **Import none of `serve`, `mcpserver`, and `hostapi`.** Take as functions, or as answers already read, what the acceptance still asks of them:
  - whether the merger and the story's agent can run: `app` has `mergerCan` and `agentCan` for tests already;
  - the merge on the forge: `acceptForge` and `acceptWait` are there for tests. `flai/cmd` passes in the merge of `flai/internal/serve/forgepass`, which S-1119 makes. The package cannot import that itself, since `delivery` may not import `serve`;
  - whether a host action is on, whether the queue batches, and whether the caller is the orchestrator in a container, which `verify.go` answers.
- **The operator text guard.** `flai/internal/serve/operator_text_test.go` reads the code of `flai/cmd` by folder. Text that leaves the folder leaves the guard with nothing failing. Add the new package to its `opScanned`, and rename the five entries of `notForTheOperator` whose functions move: `sentBackText`, `sentBackMergerText`, `app.acceptance`, `app.enqueuedEvidence`, and `notOrchestratorsToResume`. The guard also looks for helpers such as `acceptAgain` in the same package, so that one moves with its callers.
- **Helpers of `accept*.go` that other commands use** stay in `cmd`, so their callers do not change: `warnSkipped` for `formula_stop.go`, `exists` for `stream.go`, `firstLine` for ten files, and `resolveRefused` for `thread.go`.
- **The types that `--json` prints** can stay in `cmd`: 11 test files decode into `accepted`, `unfixedRefusal`, `resolveRefusal`, or `resolveAnswer`.
- **What `--json` prints has a second reader.** `flai serve` lands a story by running `flai accept` and reads its answer, `sentBack` with `Returned` among it, to tell a story sent back from one returned to review.

Added by planner-E-0048 on 2027-01-02:

- **The package is `flai/internal/accept`,** in the domain `delivery`, as `code-domains.md` says. The names that cross are listed there: 34 that it uses of the rest of `cmd`, and 15 the rest uses of it. 61 methods are declared on `app`, not the 24 of `accept.go` alone.
- **`delivery` may not import `agents`,** where `guard` is. The orchestrator's role name that the acceptance takes from `guard` is in `conventions` already.
- **Since the plan, an acceptance also asks for the delegate's agreement** on a protected path (ADR-0433). `accept_agreement_test.go` and `accept_delegate_settings_test.go` test it. `flai/internal/agreement` and `decide`, which it reads, are in `delivery` already.
- **The `operator-text` tier has to select the new folders,** as the orchestrator asked on TH-1803. That tier runs the operator text guard before review. Its paths in `system-flow.yaml` name neither `flai/internal/sendback`, where T-4845 puts text the guard reads, nor `flai/internal/accept`. So a later change to one of them alone would skip the guard, with nothing failing.
  - Add `flai/internal/sendback/*.go` and `flai/internal/accept/*.go` to that tier's paths.
  - Add `flai/internal/sendback/sendback.go` and `flai/internal/accept/accept.go` to the files that must select the tier, in `TestRepositoryCloseOutRunsTheOperatorTextGuardWhenAFileItReadsChanges` of `flai/internal/verify/select_test.go`.

Added on 2027-01-02 by planner-S-1121, which read the code again at the commit of flai 1.144.3:

- **Give the type of a refusal a name with `Refus` in it,** such as `Refusal`. The operator text guard knows a refusal by the type it is made with: `cmd`'s `exitError`, or a type whose name holds `refus`. `exitError` stays in `cmd`, with the exit code. A refusal of any other type is not read, and nothing fails.
- **Attach a refusal's buttons with `actions.WithActions`,** which the guard knows in every package. `withActions` is `cmd`'s own.
- **The name of the forge host action has to be passed in too.** `accept_remote.go` names `hostapi.ActionForge` for the button that turns it on, and `delivery` may not import `hostapi`. S-1120, which would have moved the names, was put off. Let `flai/cmd` give the name together with the answer whether the action is on.
- **One file does not hold it all.** `accept.go` has 1,971 lines, and the `source-size` tier fails a file over 2,000. Keep the division into files that `cmd` has, or divide by step.
- **A tenth test file calls a function that moves:** `accept_agreement_test.go`, new since the plan, calls `mergeStoryBranch` and `refuseMovedOn`. Done when says nine.
