---
id: T-4822
type: task
nature: improvement
title: The roles' and passes' methods on the launcher become functions over what it exports
status: backlog
parent: S-1122
owner: agent
created: 2026-12-31T13:02:45Z
updated: 2027-01-02T09:29:43Z
transitions: []
stream: S-1122
tags: [cli]
touches: [flai/internal/serve/agents_launch.go, flai/internal/serve/agents_start.go, flai/internal/serve/starved.go, flai/internal/serve/plan.go, flai/internal/serve/role.go, flai/internal/serve/orchestrate.go, flai/internal/serve/curate.go, flai/internal/serve/analyze.go, flai/internal/serve/merger.go, flai/internal/serve/readyempty.go, flai/internal/serve/refused_thread.go, flai/internal/serve/checks_thread.go, flai/internal/serve/thread_sendback.go, flai/internal/serve/dated_block.go, flai/internal/serve/kinds.go, flai/internal/serve/serve.go, flai/internal/serve/activity.go, flai/internal/serve/agent_events.go, flai/internal/serve/agents.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_state.go, flai/internal/serve/budget_thread.go, flai/internal/serve/restart.go, flai/internal/serve/start.go, flai/internal/serve/analysis_schedule.go, flai/internal/serve/assistant.go, flai/internal/serve/base.go, flai/internal/serve/curate_schedule.go, flai/internal/serve/formula_schedule.go, flai/internal/serve/imagejob.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/replan.go, flai/internal/serve/role_events.go, flai/internal/serve/role_schedule.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/analyze_test.go, flai/internal/serve/agents_test.go, flai/internal/serve/container_test.go, flai/internal/serve/curate_test.go, flai/internal/serve/dated_block_test.go, flai/internal/serve/kinds_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/plan_test.go, flai/internal/serve/readyempty_test.go, flai/internal/serve/role_test.go, flai/internal/serve/thread_sendback_test.go, flai/internal/serve/sendback_record.go, flai/internal/serve/delegate.go]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 17
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 0
          output: 13
          cache_read: 104227
          cache_write: 2859
          cost: 0.1376
---
# T-4822 The roles' and passes' methods on the launcher become functions over what it exports

## Work

Criterion 2, made ready inside `serve`. It waits for nothing.

27 methods on `launcher` stand in the roles' files, 11 in the files of threads and dated blocks, and one in `kinds.go`. A package split cannot keep them. Turn each into a function, or into a method on a type of the part that owns it, that takes what it needs of the launcher. Decide from them what the launcher offers: which fields become methods, and which decisions a role passes in. Move no file yet.

Do the other direction too. The launcher's files use names of the roles, such as `Plan`, `Analyze`, `Curate`, `Merge`, and `readyNotHeldOnAfter`. Have `serve` pass each in as a function when the launcher is made.

## Done when

- No file outside the launcher's own declares a method on `launcher`, `AgentConfig`, or `AgentRun`, and none reads an unexported field of theirs.
- No launcher file names a function of a role, a kluster, or a job file.
- The tests of `./internal/serve` pass, those that need real git too. Where a test calls one of the 39 methods, only the call changes, and no assertion.

## Notes

Added by planner-S-1122 on 2026-12-31, from a scan of the names each file uses. Nothing was compiled. The sentence on the tests in Done when was changed as TH-1811 approved.

- **The counts hold:** 27, 11, and 1. `launcher.open` in `kinds.go` is the launcher's own, as T-4813's Notes say. Besides these, `AgentConfig` has a method in `imagejob.go`, `containerImages`, and one in `refused_thread.go`, `adapterType`.
- **What a look calls.** `look` calls six of the 39 by name: `sendBackOnReplies`, `closeDatedBlocks`, `noteReadyEmpty`, `noteStarved`, `noteChecksThread`, and `noteRefusedThread`. Their order matters, and its comments say why. Keep the order in `look`, with one function given for each.
- **`Plan`, `Analyze`, `Curate`, and `Merge`** are fields of `AgentConfig` in the launcher's files, not calls of the roles, so they need nothing passed in. What the launcher does use of the roles is little: `readyNotHeldOnAfter`, `readyEmptyAuthor`, `awaitsOperator`, `hostActionOff`, `assistantName`, and `ConfirmTrigger`. All are plain helpers or names, for the base.
- **The send backs.** `agents_restart.go` reads what the kluster pass tried, with `klusterTriedNamespaces`, `readKlusterTried`, and `klusterKept`, and the threads of the rebase jobs, with `isRebaseStopped`, `openRebaseStoppedOn`, `isUncontinued`, `isRefusedText`, and `waitingSince`. S-1121 moves the rebase thread to `sendback`. Have the kluster pass give its send backs through a function.
- **More files read the launcher's fields** than declare methods: the schedules, `replan.go`, `role_events.go`, `orchestrate_hold.go`, `assistant.go`, and `tier_schedule.go`, for `log`, `warn`, `record`, and `mu` most.
- **`mu` is the one to settle first.** The roles take the launcher's lock around their own checks and starts. Offer a method that runs a function under it, not the lock itself.

Added by planner-E-0048 on 2027-01-02:

- **Two files are new since the plan.** `sendback_record.go` declares three more methods on `launcher` and four on the verify pass: the first three are the launcher's own, the others stay with the jobs. `delegate.go`, the role that decides for the operator, declares three on `launcher` and five on `Dir`. Turn its three into functions here. Its five on `Dir` wait for S-1128.
- **`code-domains.md` lists what crosses by name:** 67 names the launcher uses of the rest, 108 the rest uses of it, and the 37 methods declared on its types elsewhere. They were read from the source with its types on 2026-12-31, and replace the counts above where they differ.
- **The kluster pass and the jobs stay in `serve`.** TH-1826 dropped S-1126 and S-1127. So what the launcher uses of them, `serve` passes in, for good.
