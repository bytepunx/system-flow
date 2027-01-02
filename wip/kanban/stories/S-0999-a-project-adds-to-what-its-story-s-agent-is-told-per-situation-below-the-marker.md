---
id: S-0999
type: story
nature: feature
title: A project adds to what its story's agent is told, per situation, below the marker, and flai role list, show, and definition cover the story role
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:08:24Z
updated: 2027-01-02T09:13:49Z
transitions: []
tags: [cli, template]
topics: [cli, template, go, harness]
touches: [flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/roles/start.go, flai/internal/roles/start_test.go, flai/internal/roles/definition.go, flai/internal/roles/definition_test.go, flai/internal/check/roles_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/pilot/run_test.go, flai/cmd/role.go, flai/cmd/role_test.go, docs/users/flai-reference.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, docs/users/flai.md, design/system/flai-cli.md, design/system/strategic-agents.md, design/system/workflow-agents.md, template/CHANGELOG.md]
after: [S-0998]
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
      seconds: 1642
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 138
          output: 30268
          cache_read: 5907733
          cache_write: 181011
          cost: 3.2355
        - model: claude-opus-5-6
          input: 44
          output: 21337
          cache_read: 3175031
          cache_write: 171715
          cost: 2.4356
    - kind: orchestrator
      seconds: 231
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 54
          output: 420
          cache_read: 1675311
          cache_write: 298380
          cost: 0.7244
        - model: claude-opus-5-6
          input: 22
          output: 148
          cache_read: 819229
          cache_write: 194161
          cost: 1.2717
        - model: claude-sonnet-5-5
          input: 1
          output: 4
          cache_read: 4272
          cache_write: 3453
          cost: 0.0065
cost_of_delay:
  value: 88.24
  by: planner-E-0040
  at: 2027-01-02T09:11:51Z
forecast:
  duration: 1h
  delivery: 2027-01-02T15:39:00Z
  basis: "Its own forecast of 1h; 5th in the pull order with an in-progress limit of 2, behind S-1145, S-1146, S-0997, S-0241, S-1014 and S-0998."
  by: flai
  at: 2027-01-02T09:13:49Z
finalized:
  by: alex
  at: 2026-12-23T00:40:03Z
---
# S-0999 A project adds to what its story's agent is told, per situation, below the marker, and flai role list, show, and definition cover the story role

## Goal

A project tells its story's agent more without changing the baseline: text under a heading per situation below the marker of its `story.md` is rendered with the same fields and appended to that situation's prompt, as a strategic role's `### Start prompt` is. `flai role list`, `flai role show`, and `flai role definition` show the story role as they show the strategic roles.

## Acceptance criteria

- [ ] Text under a situation's heading in `## Project additions` of `story.md`, as the ADR names it, is rendered over that situation's fields and appended to its prompt; text outside such a heading joins the body
- [ ] A test renders each situation with and without an addition, and the prompt without one equals the baseline's
- [ ] `flai check` reports `roles.file` for an addition that does not parse or names an unknown field or situation
- [ ] `flai role list` and `flai role show` list the story role with its situations, and `flai role definition story` prints its definition
- [ ] `design/workflows/roles/README.md`, here and in the template, has a section `## A project's additions to the story role`, and `docs/users/flai.md` § Role files says how a project adds to it

## Tasks
- T-4232 The roles package cuts a story role's additions per situation and checks them
- T-4233 flai role list, show, and definition cover the story role
- T-4234 The story agent's prompt appends the project's addition for its situation
- T-4235 The roles README, the user guide, and flai-cli.md say how a project adds to the story role and how flai role shows it

## Notes

- A strategic role's additions are cut by `cutStart` and appended in `RenderStart` (`flai/internal/roles/start.go`). The story role's are the same per situation.
- The upgrade rule and operator-only acceptance of the file are S-1000's.

### Planning

- Revisited on 2027-01-02 by planner-E-0040, against main at `f26ff7b8f`, once the epic had its cost of delay input (TH-1527). The value is new. The four tasks, their layers, the touches, the forecast, and the `after` stand. The delegate confirmed the heading of an addition on TH-1531, `### Start prompt: <situation>`, and T-4232 has it.
- Revisited on 2026-12-29 by planner-S-0999, against main at `ba366f8ac`, after planner-E-0040's pass of the same day and S-0998's re-plan, which added T-4651. The four tasks, their layers, and the `after` stand. This pass adds three touches, the topic `harness`, and notes on all four tasks. The operator finalized this story on 2026-12-23, so its goal and criteria are as they stood.
- Found on this pass:
  - In a container pilot renders the prompt, from a start request that carries the project's file as JSON (T-4651). `Role.StartAdditions` is left out of JSON today, so an addition kept the same way could reach the prompt on the host and be lost in a container. T-4232 notes it and T-4234 tests it.
  - Criteria 1 and 3 hold together only if a situation's heading is recognizable as one. Text under any other heading joins the body, so under a bare `### <situation>` a misspelled situation would join the body and never be reported. Recommended for S-0997's ADR: a fixed prefix, `### Start prompt: <situation>`. Confirmed on TH-1531 on 2027-01-02.
  - Listing the baseline's story role changes what `flai role list` says of a project with no role files: `no roles` and `[]` today. T-4233 notes it.
- Touches, all files:
  - `flai/internal/roles/story.go`, `story_test.go`: layout. Where S-0998 parses the story role; the per-situation cut and its validation go beside it.
  - `flai/internal/roles/start.go`, `start_test.go`: layout. `cutStart` cuts only `### Start prompt`, and `roles.go` and `definition.go` (`Prompt`) call it; T-4232 factors out a cut by heading that `cutStart` wraps, so those callers keep their call, and `start_test.go` tests the new cut.
  - `flai/internal/roles/definition.go`, `definition_test.go`: layout. `a.roleDefinition` in `flai/cmd/role.go` builds every definition with `roles.Generate(r Role)`, which takes a strategic role, and S-0998 keeps the story role out of `roles.Baseline` and `roles.Load`. `flai role definition story` needs a generator of its own beside `Generate`. T-4233 writes it.
  - `flai/internal/check/roles_test.go`: layout. Criterion 3 asks `flai check` itself to report `roles.file`; S-0998's T-4228 makes `check_roles.go` report the story role's parse problems, so this story adds the test and leaves `check_roles.go` alone.
  - `flai/internal/harness/harness.go`, `harness_test.go`: layout. The render appends the addition; S-0998's golden test (`prompt_golden_test.go`) stays unchanged, so it is not a touch.
  - `flai/internal/pilot/run_test.go`: layout, added on this pass for T-4234's test in a container.
  - `flai/cmd/role.go`, `role_test.go`: layout. `newRoleListCmd`, `newRoleShowCmd`, `newRoleDefinitionCmd`, `printRole` (which takes a `roles.Role`, so the story role needs a printer of its own), and `a.roleDefinition`.
  - `docs/users/flai-reference.md`: layout. Generated from the command help by `make flai-reference`, and `flai/cmd/reference_test.go` fails when it is stale; the help of `flai role definition` names the built-in roles, so T-4233 regenerates it.
  - `design/workflows/roles/README.md` and its template copy, `docs/users/flai.md`: design and docs (criterion 5). Its own README section; `docs/users/flai.md` § Role files.
  - `design/system/flai-cli.md`: co-change. § Commands lists what `flai role` prints.
  - `design/system/strategic-agents.md`: co-change (9%), added on this pass. The 2026-12-23 pass left it out as unchanged, but its § Role files says what `flai role list`, `show`, and `definition` print and what `roles.file` reports, and both gain the story role.
  - `design/system/workflow-agents.md`: design, added on this pass. § Today › The story's agent describes the prompt, which now has the project's addition appended.
  - `template/CHANGELOG.md`: co-change. The template's README changes.
  - Left out from `flai touches suggest`: `docs/operators/settings.md` (19%), since the story adds no setting or host action; `docs/operators/index.md` (17%), whose advice on telling a role more S-1007 extends with its runbook; `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`, and `flai/internal/hostapi/` (3% to 11%), since the dashboard's role list (`hostapi.ProjectRoles`) is S-1005's; `design/system/workflow.md` and `project-manifest.md` (8% to 12%), which the story does not change; and the conventions (4% to 7%), which S-1006 changes.
- `after`: S-0998. This story adds to the story role parser (`flai/internal/roles/story.go`), the baseline `story.md`, and the render in `harness.Prompt` that S-0998 writes, and it reads the situation names S-0997's ADR fixes through S-0998's parser.
- Tasks: T-4232 (the cut and its check) and T-4233 (the commands and the story role's definition) together, sharing no path; then T-4234 (the render appends what T-4232 cuts); then T-4235 (the documents, after T-4233 and T-4234, whose behaviour they describe).
- Forecast 1h, over the 50m `flai forecast` gives for size 25 (118 s per unit over 197 done feature stories in the large band). It was 55m over 44m before the three touches. The reason for the 10m added is as before: the story role has no trigger, action, or charge, so it needs a printer and a definition generator of its own, and the cut runs per situation, each validated over its own fields. S-0553, which built the strategic roles' definitions and `flai role definition` over 41 paths, took 1h24m of agent time. Delivery 2027-01-02T16:44Z is the playout of flai plus those 10m; it counts no wait for the operator, whose answers S-0997 needs first.
- Cost of delay 88.24 USD a week: its 1h of the 17h forecast over the eleven open stories, of the 1500 USD a week E-0040 costs (`time_lost_per_cycle: 10h`, decided on TH-1527).
