---
id: S-0999
type: story
nature: feature
title: A project adds to what its story's agent is told, per situation, below the marker, and flai role list, show, and definition cover the story role
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:08:24Z
updated: 2026-12-23T00:40:03Z
transitions: []
tags: [cli, template]
topics: [cli, template, go]
touches: [flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/roles/start.go, flai/internal/roles/start_test.go, flai/internal/check/roles_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/cmd/role.go, flai/cmd/role_test.go, docs/users/flai-reference.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, docs/users/flai.md, design/system/flai-cli.md, template/CHANGELOG.md]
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
      seconds: 368
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 56
          output: 13709
          cache_read: 2328726
          cache_write: 86446
          cost: 1.4317
    - kind: orchestrator
      seconds: 64
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 33
          output: 209
          cache_read: 1023967
          cache_write: 185810
          cost: 0.4398
        - model: claude-sonnet-5-5
          input: 1
          output: 4
          cache_read: 4272
          cache_write: 3453
          cost: 0.0065
forecast:
  duration: 50m
  delivery: 2026-12-23T02:23:00Z
  basis: "Its own forecast of 50m; 4th in the pull order with an in-progress limit of 2, behind S-1014, S-0241, S-0997 and S-0998."
  by: flai
  at: 2026-12-22T17:47:07Z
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

- Touches, all files (re-planned by planner-S-0999):
  - `flai/internal/roles/story.go`, `story_test.go`: layout. Where S-0998 parses the story role; the per-situation cut and its validation go beside it.
  - `flai/internal/roles/start.go`, `start_test.go`: layout. `cutStart` cuts only `### Start prompt`, and `roles.go` and `definition.go` call it; T-4232 factors out a cut by heading that `cutStart` wraps, so those callers keep their call and are not touched, and `start_test.go` tests the new cut.
  - `flai/internal/check/roles_test.go`: layout. Criterion 3 asks `flai check` itself to report `roles.file`; S-0998's T-4228 makes `check_roles.go` report the story role's parse problems, so this story adds the test and leaves `check_roles.go` alone.
  - `flai/internal/harness/harness.go`, `harness_test.go`: layout. The render appends the addition; S-0998's golden test (`prompt_golden_test.go`) stays unchanged, so it is not a touch.
  - `flai/cmd/role.go`, `role_test.go`: layout. `newRoleListCmd`, `newRoleShowCmd`, `newRoleDefinitionCmd`, `printRole`, and `roleDefinition`.
  - `docs/users/flai-reference.md`: layout. Generated from the command help by `make flai-reference`, and `flai/cmd/reference_test.go` fails when it is stale; the help of `flai role definition` names the built-in roles, so T-4233 regenerates it.
  - `design/workflows/roles/README.md` and its template copy, `docs/users/flai.md`: design and docs (criterion 5). Its own README section; `docs/users/flai.md` § Role files.
  - `design/system/flai-cli.md`: co-change (63%). § Commands lists what `flai role` prints.
  - `template/CHANGELOG.md`: co-change (18%). The template's README changes.
  - Left out from `flai touches suggest`: `docs/operators/index.md` and `settings.md` (15% to 21%), since the story adds no setting or host action; the dashboard's documents, which this story does not change; and the conventions and `strategic-agents.md` (5% to 12%), which S-1006 changes.
- `after`: S-0998. This story adds to the story role parser (`flai/internal/roles/story.go`), the baseline `story.md`, and the render in `harness.Prompt` that S-0998 writes, and it reads the situation names S-0997's ADR fixes through S-0998's parser.
- Tasks: T-4232 (the cut and its check) and T-4233 (the commands) together, sharing no path; then T-4234 (the render appends what T-4232 cuts); then T-4235 (the documents, after T-4233 and T-4234, whose behaviour they describe).
- Forecast 50m, over the 34m `flai forecast` gives for size 17 (117 s per unit over 184 done feature stories in the large band). The story role has no trigger, action, or charge, so `printRole` and `roleDefinition` need a second shape beside the strategic roles'; the command reference regenerates; and the cut runs per situation, each validated over its own fields, not for one heading. The delivery is the one `flai forecast` played out (06:52), moved by the 16m added; flai's replan writes it again.
- Cost of delay: no value yet. `flai cod S-0999` finds no inputs on the story or on E-0040; TH-1527 asks the operator for them on the epic. Once they are set, this story's value is its share of E-0040's by forecast.
