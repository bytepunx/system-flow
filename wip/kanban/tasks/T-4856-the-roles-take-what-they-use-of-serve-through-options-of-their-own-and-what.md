---
id: T-4856
type: task
nature: improvement
title: The roles take what they use of serve through options of their own, and what they share with what stays in serve goes to the base
status: backlog
parent: S-1128
owner: alex
created: 2026-12-31T15:04:48Z
updated: 2027-01-02T09:49:43Z
transitions: []
stream: S-1128
tags: [cli]
touches: [flai/internal/serve/analysis_schedule.go, flai/internal/serve/analyze.go, flai/internal/serve/assistant.go, flai/internal/serve/assistanthost.go, flai/internal/serve/assistantwatch.go, flai/internal/serve/confirm.go, flai/internal/serve/curate.go, flai/internal/serve/curate_schedule.go, flai/internal/serve/formula_schedule.go, flai/internal/serve/merger.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/plan.go, flai/internal/serve/refused_thread.go, flai/internal/serve/replan.go, flai/internal/serve/role.go, flai/internal/serve/role_events.go, flai/internal/serve/role_schedule.go, flai/internal/serve/starved.go, flai/internal/serve/base.go, flai/internal/serve/remind.go, flai/internal/serve/serve.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/upgradewatch.go, flai/internal/serve/assistanthost_test.go, flai/internal/serve/base_test.go, flai/internal/serve/merger_test.go, flai/internal/serve/orchestrate_confirm_test.go, flai/internal/serve/orchestrate_hold_test.go, flai/internal/serve/orchestrate_quiet_test.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/plan_test.go, flai/internal/serve/readyempty_test.go, flai/internal/serve/refused_thread_test.go, flai/internal/serve/role_events_test.go, flai/internal/serve/serve_test.go, flai/internal/serve/delegate.go, flai/internal/serve/delegate_test.go, flai/internal/serve/flow.go, flai/internal/serve/orchestrate_reasons.go]
after: [T-4968]
---
# T-4856 The roles take what they use of serve through options of their own, and what they share with what stays in serve goes to the base

## Work

Criteria 1 and 3, made ready inside `serve`. It waits for T-4968, which cuts what the roles and the jobs use of each other, and changes some of the same files.

The roles' files cannot leave `serve` while they name its `Options`, its `Dir`, or a helper that stays. Cut each of these:

- **The options.** 16 of the roles' files take the whole `Options` of `serve`. Give the roles options of their own with only what they read, filled by `serve` in one place.
- **The state folder.** 15 methods on `Dir` of `serve` keep the state of the roles: four in `serve.go` for the reasons the orchestrator has queued, three in `role_events.go`, three in `refused_thread.go`, and five in `delegate.go`. Turn each into a function over the `Dir` of the base, in the files of the roles.
- **Helpers both sides use.** The schedule of test tiers and the watch of a template upgrade stay in `serve`, and use helpers the roles' files define. `starved.go` uses one that `remind.go` defines. Move these to the base.
- **What the commands call.** Keep each name `flai/cmd` uses of the roles as one line in `serve`'s `base.go`, which fills the roles' options. The commands then stay as they are, as S-1122 does for the launcher.

Keep the order of the looks in the loop. The comments in `serve.go` say why it matters.

Move no source file.

## Done when

- No role file names `serve`'s `Options` or `Dir`, or a declaration of a file that stays.
- The files under flai serve's state folder keep their names and their content.
- Tests cover a file of queued reasons that is missing, one that does not parse, and one that cannot be written, each with today's result.
- Tests cover a role started with no `Agent` given, which is refused as today, and `MergerCanRun` through `serve`'s one line while no flai serve runs.
- The tests of `./internal/serve`, `./cmd`, and `./internal/mcpserver` pass, those that need real git too. No assertion changed.

## Notes

Written by planner-S-1128 on 2026-12-31, from a scan of the names each file uses. Nothing was compiled. S-1119 and S-1122 land first and move some of these names, so scan again at the start.

- **What the roles read of `Options` today:** `Agent`, `Dir`, `Now`, `Logger`, `Host.Enabled`, `Host.Record`, `Workflow`, `StopGrace`, and `ImportRoots`, the last for the assistant's turns. They also hand the whole to `newLauncher` and to the helpers that ask git.
- **What `Dir` is read for:** the runs through `AgentStates`, the status through `ReadStatus` in `merger.go`, and the assistant's conversations and turn cache. S-1122 makes the first a function of the launcher's.
- **Helpers for the base:**
  - `scheduleDue`, `scheduleTrigger`, `outputRunner`, `runOutput`, and `formulaSaid`, which `tier_schedule.go` uses. The analysis scheduler uses `runOutput` too.
  - `sessionKey` and `conversationBlock` of `merger.go`, which `upgradewatch.go` uses. They read a template upgrade session, so `flai/internal/upgrade` may suit them better. If so, add its files to the touches.
  - `reminderReader` of `remind.go`, which `starved.go` uses.
- **Already below both by then:** `openRepo`, `gitOf`, and the readings of the kind of a state go to the base in S-1119, with `exists` and `withActions`. `readyEmptyAuthor`, `awaitsOperator`, `hostActionOff`, and `assistantName` go there in S-1122, and `exitCodeOf`, `acceptEnv`, and `lastLines` in T-4968.
- **`candidates.go` is not a role's.** It finds the repositories offered for import, and holds connections to their dashboards with `running`, `guard`, and `imageVerdicts` of `serve.go`. It stays, with its test, and so do `repositories`, `isRepository`, `skipScanning`, and `candidateDepth`, which only `below.go` uses besides.
- **What the launcher's look calls.** `noteReadyEmpty`, `noteStarved`, and `noteRefusedThread` are functions `serve` gives the launcher since T-4822 of S-1122. They stay so.
- **What the assistant's host gets.** `servedProject` in `assistanthost.go` answers with `Options`. It answers with the roles' options after this.
- **The delegate is a role too.** Its file, `delegate.go`, came after the count of ten methods on `Dir` this task began with. `DelegateUndecided` is read through `serve` from outside, so keep one line for it in `base.go`.

Added by planner-S-1128 on 2027-01-02, from another scan:

- **One more name to take below both:** `baselineFlow`, the baseline workflow read once. `orchestrate_reasons.go` reads it from `flow.go`, which stays. T-4813 of S-1119 does not say that it goes to the base. If it is not there yet, move it.
