---
id: S-1007
type: story
nature: feature
title: A project's own story role changes its story agent end to end with no flai release, and a runbook says how to change each part
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:10:29Z
updated: 2026-12-23T00:39:39Z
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
      seconds: 378
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 76
          output: 14921
          cache_read: 2848385
          cache_write: 74731
          cost: 1.4662
    - kind: orchestrator
      seconds: 74
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 43
          output: 296
          cache_read: 1428540
          cache_write: 192635
          cost: 0.5914
        - model: claude-sonnet-5-5
          input: 0
          output: 3
          cache_read: 4271
          cache_write: 3453
          cost: 0.0065
forecast:
  duration: 45m
  delivery: 2026-12-23T13:35:00Z
  basis: "Its own forecast of 45m; 12th in the pull order with an in-progress limit of 2, behind S-1014, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005 and S-1006."
  by: flai
  at: 2026-12-22T17:47:07Z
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

- Touches, all files:
  - `flai/internal/serve/story_role_e2e_test.go`: layout. A new test beside the launcher (`agents_launch.go`) and `suites_e2e_test.go`, the model for an end-to-end test in `serve` that imports the guard; its start path covers the prompt, the sub-agents, and the triggers, and it calls the guard and `taskdone` for the rest.
  - `docs/operators/runbooks/change-the-story-agent.md`, `docs/operators/runbooks/README.md`, `docs/operators/index.md`: docs (criteria 3 and 4). The epic names the runbook's path; the index's Runbooks row lists each runbook by name.
  - `design/system/strategic-agents.md`, `design/system/workflow-agents.md`, `docs/users/flai.md`: design and docs (criterion 5). Each earlier story wrote its own section; this one writes the overview that links them.
  - Left out from `flai touches suggest` (re-run 2026-12-17): `flai-cli.md` (71%), `flai-reference.md` (23%), `settings.md` (19%), the dashboard's documents, `workflow.md` (18%), and `template/CHANGELOG.md` (17%). The earlier stories changed each where their behaviour did, and this story adds no command, flag, setting, or template file; the template carries no operator runbooks.
- `after`:
  - S-1005: the end-to-end test runs a story through its resolved role, the last reader S-1005 points at it, and S-1005 follows S-0999, S-1002, S-1003, and S-1004, which follow S-0998 and S-1001. Each of those writes a part the test checks.
  - S-1000: the runbook tells how `flai upgrade` and acceptance treat the files, as S-1000 builds them.
- Tasks: T-4266 (the test) and T-4267 (the runbook and the overview), one layer, sharing no path. Revisited 2026-12-17 against S-0998 to S-1005 as planned: the test file is this story's alone; the documents T-4267 changes are touched by S-0998, S-0999, S-1000, S-1001, S-1003, S-1004, and S-1005 in their own sections, all of which this story follows, so the tasks stand.
- Forecast 45m, over the 21m `flai forecast` gives for size 12 (101 s per unit over only 6 stories in the medium band). The test wires the launcher, the guard, and `task_done` through a stub harness, and the runbook covers six parts. Delivery 2026-12-18T16:45Z: `flai forecast`'s 16:21Z, 12th in the pull order, moved by the 24m added; flai's replan writes it again.
- Cost of delay: no value yet. Neither S-1007 nor E-0040 has inputs; TH-1527 asks the operator for them, with `time_lost_per_cycle: 10h` on E-0040 recommended.
