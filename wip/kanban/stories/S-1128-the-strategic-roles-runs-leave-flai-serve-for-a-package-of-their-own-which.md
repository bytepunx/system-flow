---
id: S-1128
type: story
nature: improvement
title: The strategic roles' runs leave flai serve for a package of their own, which serve starts and wires to its jobs
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:01:53Z
updated: 2027-01-02T12:28:32Z
transitions: []
tags: [cli]
topics: [testing, architecture, orchestration]
touches: [flai/internal/serve/analysis_schedule.go, flai/internal/serve/analysis_schedule_test.go, flai/internal/serve/analyze.go, flai/internal/serve/analyze_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/assistanthost.go, flai/internal/serve/assistanthost_test.go, flai/internal/serve/assistantwatch.go, flai/internal/serve/assistantwatch_test.go, flai/internal/serve/builtin_triggers_test.go, flai/internal/serve/confirm.go, flai/internal/serve/confirm_test.go, flai/internal/serve/curate.go, flai/internal/serve/curate_schedule.go, flai/internal/serve/curate_schedule_test.go, flai/internal/serve/curate_test.go, flai/internal/serve/formula_schedule.go, flai/internal/serve/formula_schedule_test.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_confirm_test.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/orchestrate_hold_test.go, flai/internal/serve/orchestrate_quiet_test.go, flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/orchestrate_timeout.go, flai/internal/serve/orchestrate_timeout_test.go, flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/internal/serve/plancandidates.go, flai/internal/serve/plancandidates_test.go, flai/internal/serve/planner_triggers_test.go, flai/internal/serve/readyempty.go, flai/internal/serve/readyempty_test.go, flai/internal/serve/refused_thread.go, flai/internal/serve/refused_thread_test.go, flai/internal/serve/replan.go, flai/internal/serve/replan_test.go, flai/internal/serve/role.go, flai/internal/serve/role_events.go, flai/internal/serve/role_events_test.go, flai/internal/serve/role_schedule.go, flai/internal/serve/role_schedule_test.go, flai/internal/serve/role_test.go, flai/internal/serve/starved.go, flai/internal/serve/starved_test.go, flai/internal/serve/serve.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md, flai/internal/serve/base.go, flai/internal/serve/base_test.go, flai/internal/serve/flow.go, flai/internal/serve/jobs_test.go, flai/internal/serve/launcher_test.go, flai/internal/serve/notify.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/remind.go, flai/internal/serve/remind_test.go, flai/internal/serve/serve_test.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/tier_schedule_test.go, flai/internal/serve/upgradewatch.go, design/system/flaiover-dashboard.md, design/system/server-performance.md, design/system/strategic-agents.md, design/system/workflow-agents.md, flai/internal/serve/delegate.go, flai/internal/serve/delegate_test.go, flai/internal/serve/autoresolve.go, flai/internal/serve/checks.go, flai/internal/serve/jobwait.go, flai/internal/serve/jobwatch.go, flai/internal/serve/landsync.go, flai/internal/serve/lane_land.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergestall.go, flai/internal/serve/resolvejob.go, flai/internal/serve/verifyjob.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/landrebase_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/kluster.go, flai/internal/serve/closeoutcontinue_test.go, flai/internal/serve/checks_thread_test.go, flai/internal/serve/thread_sendback_test.go, flai/internal/serve/imagejob_test.go, flai/internal/serve/jobwatch_test.go, flai/internal/serve/quoted_output_test.go]
after: [S-1122, S-1240]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 1190
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 134
          output: 107951
          cache_read: 14386955
          cache_write: 553623
          cost: 9.4659
    - kind: orchestrator
      seconds: 466
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 46
          output: 243
          cache_read: 2777739
          cache_write: 311537
          cost: 3.9543
        - model: claude-sonnet-5-6
          input: 4
          output: 12
          cache_read: 116629
          cache_write: 7345
          cost: 0.0601
cost_of_delay:
  value: 91.88
  by: system-flow
  at: 2027-01-02T09:33:28Z
forecast:
  duration: 3h50m
  delivery: 2027-01-04T05:49:00Z
  basis: "Its own forecast of 3h50m; 30th in the pull order with an in-progress limit of 2, behind S-1148, S-1167, S-1159, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126 and S-1127."
  by: flai
  at: 2027-01-02T12:28:32Z
finalized:
  by: orchestrator
  at: 2027-01-02T09:42:17Z
---
# S-1128 The strategic roles' runs leave flai serve for a package of their own, which serve starts and wires to its jobs

## Goal

A story that changes when a planner, an orchestrator, a curator, an analyzer, the delegate, or the assistant runs tests those roles alone, and one that changes another part of `serve` no longer runs their tests. What is left of `serve` is small enough that its tests can run for a change to any part.

## Acceptance criteria

- [ ] A package holds what starts each strategic role, on an event, a schedule, or the operator's word, what holds it, and what follows its run. It imports the base and launcher packages, and not `serve`. What a role asks of a job, `serve` passes in.
- [ ] `serve` holds the loop, the registry of projects, the kluster pass, the jobs with the merge queue pass, the host's upkeep, and the wiring. `code-domains.md` lists each file that stays, with the reason it is not in a part.
- [ ] Behaviour is unchanged. Every test function of the moved files still exists and passes, in the package of the code it tests, and the narrative holds the count before and after.
- [ ] A test in `serve` covers the boundary: an event of the project starts the role whose file names it, once the coalescing window has passed, and a refused start opens its thread.
- [ ] `flai/domains.yaml` holds the package, and the domain check passes with no new exception.
- [ ] `code-domains.md` has this split's row in its table of figures: the packages and test time a change to a role's start selects, before and after, and the time of what is left of `serve`, against the target named there. If the target is not met, the operator has decided on a thread whether the split is kept.

## Tasks
- T-4833 The strategic roles' files and tests move to a package over the launcher
- T-4834 serve's own files are listed with why each stays, and one test follows an event through its parts
- T-4835 The figures of the roles split and the shape of what is left of serve go into code-domains.md
- T-4856 The roles take what they use of serve through options of their own, and what they share with what stays in serve goes to the base
- T-4857 The roles' tests stand on a lab of their own, and those that run a role with the loop or a job stay with serve
- T-4968 What the roles and the jobs use of each other goes to the base, or serve passes it in

## Notes

- Move, do not rewrite.
- Land it while no other story that changes `serve` is in progress.

### Planning

Planned on 2026-12-31 by planner-E-0048, revisited the same day by planner-S-1128, whose plan the orchestrator approved on TH-1817, and again on 2027-01-02, first by planner-E-0048, as TH-1826 decided, and then by planner-S-1128.

- **Its place in the epic:** right after the launcher. The kluster pass and the jobs stay in `serve`, since TH-1826 dropped S-1126 and S-1127.
- `after` S-1122: this package imports the launcher package S-1122 writes, of which the roles use 74 names, and through it S-1119's base.
- `after` S-1240: that story makes the six slow tests of `serve` quick, all six the roles', and then restates this split's target in `code-domains.md`. T-4835 reads the target there.
- **What S-1117 found:** the roles' tests take 61 s of the 121 s of `serve`'s, 40 of them the waits of the six. 59 of the 90 stories that changed `serve` changed no role. That is about 40 s a story today and 14 s once the six are quick. The target is 17 s less for a change to another part of `serve`.
- **Where it goes:** `flai/internal/serve/roleruns`, in the domain `serve`.
- Layers, one task each, since all but the last change one Go package: T-4968 cuts what the roles and the jobs use of each other; T-4856 cuts the options, the state folder, and the shared helpers; T-4857 sorts the tests; T-4833 moves the files; T-4834 goes through what stays; T-4835 measures. The first three leave `serve` working. If the story grows past a few sessions, cut it after the third.
- What stays though it looks like a role's: `candidates.go` finds repositories to import, and `releasewait.go` watches for releases never published.
- **What the last revisit found,** as notes on the tasks, whose Work and Done when stand:
  - T-4835: both times are taken in one session, before and after. S-1240's time is from before the launcher leaves, so it would credit this split with the launcher's saving.
  - T-4968: `kluster.go` calls `news` of `replan.go`, which no task named.
  - T-4857: `serve` has 1,287 tests now, 324 of them the roles'. Three more test files are on both sides.
  - T-4833: eight test files read others by a path that gets one folder longer, and the `operator-text` tier has to select the new package.
- Touches, all files:
  - Declared and kept: the roles' files are layout. `base.go`, `base_test.go`, and `launcher_test.go` come from S-1119 and S-1122. `jobs_test.go` is a new file of T-4857. `flow.go`, `notify.go`, `remind.go`, `tier_schedule.go`, `upgradewatch.go`, and three of their tests stay in `serve` and share names or test helpers with the roles.
  - Added on 2027-01-02 by planner-E-0048: `delegate.go` and `delegate_test.go`, and for T-4968 and T-4857 ten files of the jobs and the checks, with three of their tests. They define or use the names that cross, by `code-domains.md` and a search for each.
  - Added by the last revisit, by a search for every name the roles share with the rest: `kluster.go`, and six test files that share a helper or a name with the roles' tests, `closeoutcontinue_test.go`, `checks_thread_test.go`, `thread_sendback_test.go`, `quoted_output_test.go`, `imagejob_test.go`, and `jobwatch_test.go`.
  - A guard: `operator_text_test.go` reads `flai/internal/serve` by folder.
  - Design: `flaiover-dashboard.md`, `server-performance.md`, `strategic-agents.md`, and `workflow-agents.md` name files that move.
  - Left out: the new package's files, which are the moved ones under their names, and the files of the launcher and the base in their new folders. `system-flow.yaml` is left out too, since S-1122 widens the tier's pattern for every package under `serve`. So are the guides `flai touches suggest` lists, which change with a command, and this story changes none.
- Forecast 3h50m, up from 3h30m. `flai forecast` gives 3h31m with the new touches, and two runs of the whole module's tests, before and after, add about 20 minutes.
- Cost of delay 91.88 USD a week, kept as planner-E-0048 set it. It is the story's share by forecast of E-0048's 900, as S-1240's Notes say. `flai cod` gives 87.70, since it counts the dropped stories too and gives S-1240 no more than its share. The shares add up to the 900, so one is not changed alone for 20 minutes of forecast.
