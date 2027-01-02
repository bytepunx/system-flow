---
id: S-1007
type: story
nature: feature
title: A project's own story role changes its story agent end to end with no flai release, and a runbook says how to change each part
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:10:29Z
updated: 2027-01-02T12:28:32Z
transitions: []
tags: [cli, template, conventions]
topics: [cli, template, conventions]
touches: [flai/internal/serve/story_role_e2e_test.go, docs/operators/runbooks/change-the-story-agent.md, docs/operators/runbooks/README.md, docs/operators/index.md, design/system/strategic-agents.md, design/system/workflow-agents.md, docs/users/flai.md]
after: [S-1005, S-1000]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 811
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 114
          output: 24806
          cache_read: 3866834
          cache_write: 123430
          cost: 2.2573
        - model: claude-opus-5-6
          input: 40
          output: 20481
          cache_read: 2771189
          cache_write: 180138
          cost: 2.4051
    - kind: orchestrator
      seconds: 233
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 53
          output: 354
          cache_read: 1699054
          cache_write: 251969
          cost: 0.7146
        - model: claude-opus-5-6
          input: 30
          output: 261
          cache_read: 1508278
          cache_write: 204902
          cost: 2.1735
        - model: claude-sonnet-5-5
          input: 0
          output: 3
          cache_read: 4271
          cache_write: 3453
          cost: 0.0065
        - model: claude-sonnet-5-6
          input: 18
          output: 110
          cache_read: 699779
          cache_write: 155563
          cost: 0.461
cost_of_delay:
  value: 88.24
  by: planner-E-0040
  at: 2027-01-02T09:13:04Z
forecast:
  duration: 1h
  delivery: 2027-01-03T13:03:00Z
  basis: "Its own forecast of 1h; 20th in the pull order with an in-progress limit of 2, behind S-1148, S-1167, S-1159, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005 and S-1006."
  by: flai
  at: 2027-01-02T12:28:32Z
finalized:
  by: alex
  at: 2026-12-23T00:39:39Z
---
# S-1007 A project's own story role changes its story agent end to end with no flai release, and a runbook says how to change each part

## Goal

E-0040's outcome, shown end to end: a project's own `story.md`, changed in a story, changes what a story's agent is told, which sub-agents it has, what the guard allows it, when `flai serve` starts it, and what `task_done` does, with no flai release; and a project without the file behaves as today. A runbook tells the operator how to change each part.

## Acceptance criteria

- [ ] One test builds a project with its own `story.md` and sub-agent role files, starts a story's agent through `flai serve`'s launcher with a stub harness, and finds the project's prompt text, sub-agents, a grant the guard allows, a trigger left out that starts nothing, and a loop step left out that `task_done` skips
- [ ] The same test without the files finds today's prompt, sub-agents, verdicts, starts, and steps
- [ ] `docs/operators/runbooks/change-the-story-agent.md` says how to change each part: what the agent is told and its additions, its sub-agents, what it may do, when it starts, its task loop, and a second story role; that the change is a story the operator accepts; and how `flai upgrade` treats the files
- [ ] `docs/operators/runbooks/README.md` and `docs/operators/index.md` list the runbook
- [ ] `design/system/strategic-agents.md` § Role files, `design/system/workflow-agents.md` § Today, and `docs/users/flai.md` § Who works a story: its agent describe the story role as built and link the runbook

## Tasks
- T-4266 An end-to-end test runs a story through a project's own story role and through the baseline
- T-4267 A runbook says how to change each part of the story's agent, and the design and guides link it

## Notes

- `docs/operators/runbooks/change-the-board.md` is the model for the runbook.
- The parts the test covers are built by S-0998 and S-0999 (prompt and additions), S-1001 (sub-agents), S-1002 (grants), S-1003 (triggers), S-1004 (loop), and S-1005 (role per story); S-1000 decides how upgrade and acceptance treat the files, which the runbook tells.

### Planning

- Revisited on 2027-01-02 by planner-E-0040, against main at `f26ff7b8f`, once the epic had its cost of delay input (TH-1527). The value is new. The two tasks, the touches, the forecast, and the `after` stand. T-4267 tells in the runbook, too, who may change the mapping (S-1005) and that the delegate cannot agree to a change of these files (S-1000).
- Revisited on 2026-12-29 by planner-S-1007, after planner-E-0040 the same day, against main at `ba366f8ac`. The two tasks, their one layer, the seven touches, and `after` stand. The forecast went up to 1h, and both tasks gained Notes. The operator finalized this story on 2026-12-23, so its goal and criteria are as they stood.
- Found on this pass:
  - **The test needs the built flai, so it cannot run under `-short`.** The hook loads a role file in `guardRole` in `flai/cmd/guard.go`, which a test in `serve` cannot call, since `flai/cmd` imports `serve`. The earlier plans had the test call the guard in process, which would skip the load it is there to show. T-4266's Done when asked for `-short` too, and was changed as agreed on TH-1728.
  - **The role files must be committed on main in the test.** S-1002 and S-1004 plan to read them there with git, for S-0997's ADR to settle (TH-1534, TH-1536).
- Touches, all files:
  - `flai/internal/serve/story_role_e2e_test.go`: layout. A new test beside the launcher (`agents_launch.go`), `suites_e2e_test.go`, and the package's labs and `buildFlai`, which only this package can use. The launcher runs in process for the prompt, the sub-agents, and the triggers; the built `flai guard` and `flai task done` run for the rest.
  - `docs/operators/runbooks/change-the-story-agent.md`, `docs/operators/runbooks/README.md`, `docs/operators/index.md`: docs (criteria 3 and 4). The epic names the runbook's path; the index's Runbooks row lists each runbook by name.
  - `design/system/strategic-agents.md`, `design/system/workflow-agents.md`, `docs/users/flai.md`: design and docs (criterion 5). Each earlier story wrote its own section; this one writes the overview that links them.
  - Left out from `flai touches suggest`: `flai-cli.md` (69%), `flai-reference.md` (24%), the dashboard's documents and `workflow.md` (18% to 19%), `settings.md` (18%), `template/CHANGELOG.md` (16%), `design/adrs/README.md` (13%), `project-manifest.md` (12%), and the rest, 7% or less. The earlier stories change each where their behaviour does, and this story adds no command, flag, setting, ADR, or template file; the template carries no operator runbooks.
  - Left out: `design/workflows/roles/README.md`, which S-0998 to S-1005 write. The runbook links it. A link back was proposed and withdrawn on TH-1539, since the template's copy would link a runbook the template does not carry.
- `after`:
  - S-1005: the end-to-end test runs a story through its resolved role, the last reader S-1005 points at it, and S-1005 follows S-0999, S-1002, S-1003, and S-1004, which follow S-0998 and S-1001. Each of those writes a part the test checks.
  - S-1000: the runbook tells how `flai upgrade` and acceptance treat the files, as S-1000 builds them.
  - Not S-1006, which moves rules between the conventions and the baseline `story.md`. The test compares with the baseline's own render, and the runbook names no rule that may move, so neither reads what S-1006 writes.
- Tasks: T-4266 (the test) and T-4267 (the runbook and the overview), one layer, sharing no path.
- Forecast 1h, up from 45m, over the 21m `flai forecast` gives for size 12 (101 s per unit over only 6 stories in the medium band). S-0815 wrote end-to-end tests in this package and a runbook section, had the same size and the same 45m forecast, and took 1h20m of agent time (4775 s). It also covered `flai/cmd` and the dashboard and fixed two issues, so this story should take less. Delivery 2027-01-03T03:36Z is the playout of flai plus the 39m added. It counts no wait for the operator.
- Cost of delay 88.24 USD a week: its 1h of the 17h forecast over the eleven open stories, of the 1500 USD a week E-0040 costs (`time_lost_per_cycle: 10h`, decided on TH-1527).
