---
id: S-0999
type: story
nature: feature
title: A project adds to what its story's agent is told, per situation, below the marker, and flai role list, show, and definition cover the story role
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:08:24Z
updated: 2027-01-02T12:08:20Z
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
      seconds: 1795
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 138
          output: 30268
          cache_read: 5907733
          cache_write: 181011
          cost: 3.2355
        - model: claude-opus-5-6
          input: 86
          output: 39071
          cache_read: 6243357
          cache_write: 530365
          cost: 5.7754
    - kind: orchestrator
      seconds: 260
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 54
          output: 420
          cache_read: 1675311
          cache_write: 298380
          cost: 0.7244
        - model: claude-opus-5-6
          input: 27
          output: 176
          cache_read: 1117381
          cache_write: 248567
          cost: 1.7217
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
  delivery: 2027-01-02T21:19:00Z
  basis: "Its own forecast of 1h; 12th in the pull order with an in-progress limit of 2, behind S-1148, S-1160, S-1167, S-1159, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014 and S-0998."
  by: flai
  at: 2027-01-02T12:08:20Z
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

- Revisited on 2027-01-02 by planner-S-0999, against main at `1d37dbfed`, after the delegate answered TH-1531, and after planner-E-0040's pass of the same day, which wrote the value. The four tasks, their layers, the touches, the `after`, the forecast, and the value stand. This pass adds notes to all four tasks, from what was confirmed for S-0997's ADR, which has the last word:
  - The heading of an addition is `### Start prompt: <situation>` (TH-1531). `flai check` reports a `### Start prompt` with no situation, and a misspelled situation, as `roles.file`.
  - An addition that names a situation or field this flai does not know fails `flai check` and does not stop a start: that addition alone is left out, with a warning (TH-1536). One that does not parse stops the start. T-4232, T-4233, and T-4234 have both.
  - A start reads `story.md` from the main branch (TH-1534), and `flai role` reads the checkout it runs in. T-4233 and T-4235 say so to the reader.
- Revisited on 2026-12-29 by planner-S-0999, against main at `ba366f8ac`, after planner-E-0040's pass of the same day and S-0998's re-plan, which added T-4651. The four tasks, their layers, and the `after` stand. This pass adds three touches, the topic `harness`, and notes on all four tasks. The operator finalized this story on 2026-12-23, so its goal and criteria are as they stood.
- Found on that pass:
  - In a container pilot renders the prompt, from a start request that carries the project's file as JSON (T-4651). `Role.StartAdditions` is left out of JSON today, so an addition kept the same way could reach the prompt on the host and be lost in a container. T-4232 notes it and T-4234 tests it.
  - Criteria 1 and 3 hold together only if a situation's heading is recognizable as one. Text under any other heading joins the body, so under a bare `### <situation>` a misspelled situation would join the body and never be reported. The fixed prefix, confirmed on TH-1531, settles it.
  - Listing the baseline's story role changes what `flai role list` says of a project with no role files: `no roles` and `[]` today. T-4233 notes it.
- Touches, all files:
  - `flai/internal/roles/story.go`, `story_test.go`: layout. Where S-0998 parses the story role; the per-situation cut and its validation go beside it.
  - `flai/internal/roles/start.go`, `start_test.go`: layout. `cutStart` cuts only `### Start prompt`, and `roles.go` and `definition.go` (`Prompt`) call it; T-4232 factors out a cut by heading that `cutStart` wraps, so those callers keep their call, and `start_test.go` tests the new cut.
  - `flai/internal/roles/definition.go`, `definition_test.go`: layout. `a.roleDefinition` in `flai/cmd/role.go` builds every definition with `roles.Generate(r Role)`, which takes a strategic role, and S-0998 keeps the story role out of `roles.Baseline` and `roles.Load`. `flai role definition story` needs a generator of its own beside `Generate`. T-4233 writes it.
  - `flai/internal/check/roles_test.go`: layout. Criterion 3 asks `flai check` itself to report `roles.file`; S-0998's T-4228 makes `check_roles.go` report the story role's parse problems, so this story adds the test and leaves `check_roles.go` alone.
  - `flai/internal/harness/harness.go`, `harness_test.go`: layout. The render appends the addition; S-0998's golden test (`prompt_golden_test.go`) stays unchanged, so it is not a touch.
  - `flai/internal/pilot/run_test.go`: layout, for T-4234's test in a container.
  - `flai/cmd/role.go`, `role_test.go`: layout. `newRoleListCmd`, `newRoleShowCmd`, `newRoleDefinitionCmd`, `printRole` (which takes a `roles.Role`, so the story role needs a printer of its own), and `a.roleDefinition`.
  - `docs/users/flai-reference.md`: layout. Generated from the command help by `make flai-reference`, and `flai/cmd/reference_test.go` fails when it is stale; the help of `flai role definition` names the built-in roles, so T-4233 regenerates it.
  - `design/workflows/roles/README.md` and its template copy, `docs/users/flai.md`: design and docs (criterion 5). Its own README section; `docs/users/flai.md` § Role files.
  - `design/system/flai-cli.md`: co-change. § Commands lists what `flai role` prints.
  - `design/system/strategic-agents.md`: co-change. Its § Role files says what `flai role list`, `show`, and `definition` print and what `roles.file` reports, and both gain the story role.
  - `design/system/workflow-agents.md`: design. § Today › The story's agent describes the prompt, which now has the project's addition appended.
  - `template/CHANGELOG.md`: co-change. The template's README changes.
  - Left out from `flai touches suggest`, run again on 2027-01-02: `docs/operators/settings.md` (18%), since the story adds no setting or host action; `docs/operators/index.md` (17%), whose advice on telling a role more S-1007 extends with its runbook; `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md` (11%), since the dashboard's role list (`hostapi.ProjectRoles`) is S-1005's; `design/system/workflow.md` and `project-manifest.md` (8% to 13%), which the story does not change; `design/adrs/README.md` (9%), since S-0997 writes the ADR; the conventions (5% to 6%), which S-1006 changes; and the rest, at 5% or less, which no criterion reaches.
- `after`: S-0998. This story adds to the story role parser (`flai/internal/roles/story.go`), the baseline `story.md`, and the render in `harness.Prompt` that S-0998 writes, and it reads the situation names S-0997's ADR fixes through S-0998's parser.
- Tasks: T-4232 (the cut and its check) and T-4233 (the commands and the story role's definition) together, sharing no path; then T-4234 (the render appends what T-4232 cuts); then T-4235 (the documents, after T-4233 and T-4234, whose behaviour they describe).
- Forecast 1h, over the 50m `flai forecast` gives for size 25 (118 s per unit over 197 done feature stories in the large band). The reason for the 10m added: the story role has no trigger, action, or charge, so it needs a printer and a definition generator of its own, and the cut runs per situation, each validated over its own fields. The unknown names of TH-1536 add tests here and no new path, since S-0998's reader already reports them, so the 1h stands. S-0553, which built the strategic roles' definitions and `flai role definition` over 41 paths, took 1h24m of agent time. Delivery 2027-01-02T15:39Z is flai's playout with the 1h; it counts no wait for the operator, whose answers S-0997 needs first.
- Cost of delay 88.24 USD a week, as `flai cod` gives it: its 1h of the 17h forecast over the eleven open stories, of the 1500 USD a week E-0040 costs (`time_lost_per_cycle: 10h`, decided on TH-1527).
