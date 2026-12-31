---
id: S-1128
type: story
nature: improvement
title: The strategic roles' runs leave flai serve for a package of their own, and serve only starts its parts and wires them together
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:01:53Z
updated: 2026-12-31T13:20:53Z
transitions: []
tags: [cli]
topics: [testing, architecture, orchestration]
touches: [flai/internal/serve/analysis_schedule.go, flai/internal/serve/analysis_schedule_test.go, flai/internal/serve/analyze.go, flai/internal/serve/analyze_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/assistanthost.go, flai/internal/serve/assistanthost_test.go, flai/internal/serve/assistantwatch.go, flai/internal/serve/assistantwatch_test.go, flai/internal/serve/builtin_triggers_test.go, flai/internal/serve/candidates.go, flai/internal/serve/candidates_test.go, flai/internal/serve/confirm.go, flai/internal/serve/confirm_test.go, flai/internal/serve/curate.go, flai/internal/serve/curate_schedule.go, flai/internal/serve/curate_schedule_test.go, flai/internal/serve/curate_test.go, flai/internal/serve/formula_schedule.go, flai/internal/serve/formula_schedule_test.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_confirm_test.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/orchestrate_hold_test.go, flai/internal/serve/orchestrate_quiet_test.go, flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/orchestrate_timeout.go, flai/internal/serve/orchestrate_timeout_test.go, flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/internal/serve/plancandidates.go, flai/internal/serve/plancandidates_test.go, flai/internal/serve/planner_triggers_test.go, flai/internal/serve/readyempty.go, flai/internal/serve/readyempty_test.go, flai/internal/serve/refused_thread.go, flai/internal/serve/refused_thread_test.go, flai/internal/serve/replan.go, flai/internal/serve/replan_test.go, flai/internal/serve/role.go, flai/internal/serve/role_events.go, flai/internal/serve/role_events_test.go, flai/internal/serve/role_schedule.go, flai/internal/serve/role_schedule_test.go, flai/internal/serve/role_test.go, flai/internal/serve/starved.go, flai/internal/serve/starved_test.go, flai/internal/serve/serve.go, flai/cmd/plan.go, flai/cmd/analyze.go, flai/cmd/curate.go, flai/cmd/role.go, flai/cmd/assistant.go, flai/cmd/mcp_judge.go, flai/internal/mcpserver/orchestrator_threads_test.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md]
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
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 0
          output: 5
          cache_read: 43594
          cache_write: 10148
          cost: 0.0689
draft: true
forecast:
  duration: 3h
  delivery: 2027-01-03T19:26:00Z
  basis: "Its own forecast of 3h; 33rd in the pull order with an in-progress limit of 1, behind S-1102, S-1096, S-1105, S-1108, S-1113, S-1014, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1117, S-1118, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126 and S-1127."
  by: flai
  at: 2026-12-31T13:20:53Z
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

## Notes

- Move, do not rewrite.
- Land it while no other story that changes `serve` is in progress.

### Planning

Planned on 2026-12-31 by planner-E-0048.

- `after` S-1127: the roles read the jobs' ends and ask for jobs, by the planner's reading through 10 names such as `jobEnded` and `writeNewRequest`, so this package imports the one S-1127 writes. Through it, it also has S-1122's launcher, of which the roles use 51 names.
- It is last because every other part is below it. The part is 9,800 lines of source and 14,700 of tests, with 288 test functions.
- What stays in `serve` by this plan is its loop and the host's upkeep: images, components, upgrades, notices, and schedules of tiers, about 7,000 lines. S-1117's map says whether the host's upkeep should be a part of its own.
- Touches: the roles' files are layout. The commands use the roles' exported names. `orchestrator_threads_test.go` is the one test of `mcpserver` that imports `serve`.
- Forecast 3h, against the 2h27m `flai forecast` gives from the touches and the criteria. It is a move of 24,500 lines, and what stays in serve is then gone through file by file.
- Delivery 2027-01-03T18:26:00Z is the playout's, moved by that difference. It counts the stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
