---
id: S-1128
type: story
nature: improvement
title: The strategic roles' runs leave flai serve for a package of their own, and serve only starts its parts and wires them together
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:01:53Z
updated: 2027-01-01T03:20:53Z
transitions: []
tags: [cli]
topics: [testing, architecture, orchestration]
touches: [flai/internal/serve/analysis_schedule.go, flai/internal/serve/analysis_schedule_test.go, flai/internal/serve/analyze.go, flai/internal/serve/analyze_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/assistanthost.go, flai/internal/serve/assistanthost_test.go, flai/internal/serve/assistantwatch.go, flai/internal/serve/assistantwatch_test.go, flai/internal/serve/builtin_triggers_test.go, flai/internal/serve/confirm.go, flai/internal/serve/confirm_test.go, flai/internal/serve/curate.go, flai/internal/serve/curate_schedule.go, flai/internal/serve/curate_schedule_test.go, flai/internal/serve/curate_test.go, flai/internal/serve/formula_schedule.go, flai/internal/serve/formula_schedule_test.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_confirm_test.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/orchestrate_hold_test.go, flai/internal/serve/orchestrate_quiet_test.go, flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/orchestrate_timeout.go, flai/internal/serve/orchestrate_timeout_test.go, flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/internal/serve/plancandidates.go, flai/internal/serve/plancandidates_test.go, flai/internal/serve/planner_triggers_test.go, flai/internal/serve/readyempty.go, flai/internal/serve/readyempty_test.go, flai/internal/serve/refused_thread.go, flai/internal/serve/refused_thread_test.go, flai/internal/serve/replan.go, flai/internal/serve/replan_test.go, flai/internal/serve/role.go, flai/internal/serve/role_events.go, flai/internal/serve/role_events_test.go, flai/internal/serve/role_schedule.go, flai/internal/serve/role_schedule_test.go, flai/internal/serve/role_test.go, flai/internal/serve/starved.go, flai/internal/serve/starved_test.go, flai/internal/serve/serve.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md, flai/internal/serve/base.go, flai/internal/serve/base_test.go, flai/internal/serve/flow.go, flai/internal/serve/jobs_test.go, flai/internal/serve/launcher_test.go, flai/internal/serve/notify.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/remind.go, flai/internal/serve/remind_test.go, flai/internal/serve/serve_test.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/tier_schedule_test.go, flai/internal/serve/upgradewatch.go, design/system/flaiover-dashboard.md, design/system/server-performance.md, design/system/strategic-agents.md, design/system/workflow-agents.md]
after: [S-1127]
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
      seconds: 894
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 90
          output: 74737
          cache_read: 10639376
          cache_write: 322784
          cost: 6.2052
    - kind: orchestrator
      seconds: 374
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 40
          output: 221
          cache_read: 2258180
          cache_write: 265345
          cost: 3.2332
draft: true
forecast:
  duration: 3h
  delivery: 2027-01-03T12:55:00Z
  basis: "Its own forecast of 3h; 37th in the pull order with an in-progress limit of 2, behind S-1134, S-1014, S-1135, S-1137, S-1136, S-1138, S-1139, S-1140, S-1141, S-1142, S-1143, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1118, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126 and S-1127."
  by: flai
  at: 2027-01-01T03:20:53Z
---
# S-1128 The strategic roles' runs leave flai serve for a package of their own, and serve only starts its parts and wires them together

## Goal

A story that changes when a planner, an orchestrator, a curator, an analyzer, or the assistant runs tests those roles alone. What is left of `serve` starts its parts, looks at the projects, and passes one part's news to another. It is small enough that its tests can run for a change to any part.

## Acceptance criteria

- [ ] A package holds what starts each strategic role, on an event, a schedule, or the operator's word, what holds it, and what follows its run. It imports the base, launcher, and jobs packages, and not `serve`.
- [ ] `serve` holds the loop, the registry of projects, and the wiring. `code-domains.md` lists each file that stays, with the reason it is not in a part.
- [ ] Behaviour is unchanged. Every test function of the moved files still exists and passes, in the package of the code it tests, and the narrative holds the count before and after.
- [ ] A test in `serve` covers the boundary: an event of the project starts the role whose file names it, once the coalescing window has passed, and a refused start opens its thread.
- [ ] `flai/domains.yaml` holds the package, the domain check passes, and no exception between the parts of `serve` is left.
- [ ] `code-domains.md` has this split's row in its table of figures: the packages and test time a change to a role's start selects, before and after, and the time of what is left of `serve`, against the target named there. If the target is not met, the operator has decided on a thread whether the split is kept.

## Tasks
- T-4833 The strategic roles' files and tests move to a package over the launcher and the jobs
- T-4834 serve holds its loop, its registry, and its wiring, and one test follows an event through its parts
- T-4835 The figures of the roles split and the shape of what is left of serve go into code-domains.md
- T-4856 The roles take what they use of serve through options of their own, and what they share with what stays in serve goes to the base
- T-4857 The roles' tests stand on a lab of their own, and those that run a role with the loop or a job stay with serve

## Notes

- Move, do not rewrite.
- Land it while no other story that changes `serve` is in progress.

### Planning

Planned on 2026-12-31 by planner-E-0048, and revisited the same day by planner-S-1128. TH-1817 summarises the plan, which the orchestrator approved there.

- `after` S-1127: the merger asks for a rebase to go on, the orchestrator asks whether the queue batches, and the assistant's watch uses the words `jobStarted` and `jobEnded`. So this package imports the one S-1127 writes. Through it, it also has S-1122's launcher, of which the roles use about 50 names, and S-1119's base.
- Layers, one task each, since all but the last change one Go package: T-4856 cuts the options, the state folder, and the shared helpers; T-4857 sorts the tests; T-4833 moves the files; T-4834 goes through what stays; T-4835 measures. The first two leave `serve` working.
- What crosses, counted again by a scan of the names each file uses:
  - 16 of the roles' files take the whole `Options` of `serve`, and ten methods on its `Dir` keep the roles' state. No task named these, so T-4856 is new.
  - What stays in `serve` uses seven helpers of the roles', in `tier_schedule.go` and `upgradewatch.go`, and the roles use one of `remind.go`.
  - `candidates.go` finds repositories to import and holds no role, so it stays.
  - The roles' tests share labs with the reminders, the test tiers, the jobs, and the loop, so T-4857 is new.
- The part is 9,500 lines of source and 14,400 of tests, with 290 of the 1,236 test functions of `serve`.
- What stays in `serve` is 20 source files with about 6,600 lines, and 174 tests. The host's upkeep is the larger half: images, components, upgrades, reminders, and test tiers. S-1117's map says whether it should be a part of its own.
- What there is to gain, for S-1117 to check:
  - In eight recorded whole runs of 15 and 16 November, the tests of these files took 30 to 32 s of the 61 to 66 s of `serve`'s. The launcher's took 13 to 15 s, what stays 13 to 14 s, the kluster pass's about 3 s, the forge pass's about 1.5 s, and the jobs' about 1 s. 178 of the 290 tests existed then.
  - On 2026-12-31 the orchestrator ran `serve`'s short tests, and they took 111 s. Six slow tests of these files took about 40 s of it, waiting in the cleanup of their lab. T-4835's Notes name them and the cause. If they are made quick first, that is no saving of this split.
  - Of the 90 stories that changed `serve` in December, 30 changed these files, and 6 changed nothing else in `serve`. 4 of the 6 also changed `flai/cmd`. The other 60 changed no role, and would have skipped these tests.
- For the operator, once S-1117 is accepted, on a new thread with its figures and with the question whether S-1126 is built: whether this split comes before S-1126 and S-1127. It may save more than both together. It could follow S-1122 if `serve` passes in the little the roles use of the jobs, and T-4834's last clean-up would then go to whichever split is last. `after` stays as it is until then.
- Decided on TH-1817: three passages of T-4833's Work were changed, and nine touches were dropped. Whether the six slow tests are made quick first is asked on a thread on E-0048.
- Touches, all files:
  - Declared by planner-E-0048 and kept: the roles' files are layout. Nine were dropped, since the story changes none of them: `candidates.go` and its test, six files of `flai/cmd`, whose names `serve` keeps, and `orchestrator_threads_test.go`.
  - Added as layout: `base.go`, `base_test.go`, and `launcher_test.go` come from S-1119 and S-1122, and `jobs_test.go` from S-1127. `flow.go`, `notify.go`, `remind.go`, `tier_schedule.go`, `upgradewatch.go`, and three of their tests stay in `serve` and share names or test helpers with the roles.
  - Added as a guard: `operator_text_test.go` reads `flai/internal/serve` by folder.
  - Added as design: `flaiover-dashboard.md`, `server-performance.md`, `strategic-agents.md`, and `workflow-agents.md` name files that move.
  - Left out: the new package's folder, which S-1117 names, and the files of the launcher, the base, and the jobs, which will be in folders S-1117 names. The documents `flai touches suggest` lists, such as `docs/users/flai.md`, change with a command, and this story changes none.
- Forecast 3h, as before. `flai forecast` counts 128 s for each of the 71 files and 6 criteria, which gives 2h44m. One run of the whole module's tests for the figures adds about 13 minutes, rounded up.
- Delivery 2027-01-03T17:59:00Z is the playout's, for a story of 3h. It counts the stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
