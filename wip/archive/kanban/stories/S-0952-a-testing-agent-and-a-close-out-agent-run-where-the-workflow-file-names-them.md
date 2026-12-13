---
id: S-0952
type: story
nature: feature
title: A testing agent and a close-out agent run where the workflow file names them, each on the harness and model the operator chose
status: cancelled
parent: E-0038
owner: alex
created: 2026-12-11T19:10:29Z
updated: 2026-12-12T07:29:39Z
transitions:
  - to: cancelled
    at: 2026-12-12T07:29:39Z
    by: alex
tags: [cli]
topics: [agents, workflow, harness]
touches: [flai/internal/workflow/workflow.go, flai/internal/workflow/runs.go, flai/internal/workflow/runs_test.go, flai/internal/workflow/validate.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, template/root/design/workflows/board.md, design/system/workflow.md, design/system/workflow-agents.md, docs/operators/settings.md, docs/users/flai.md]
after: [S-0951, S-0944]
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
    - kind: orchestrator
      seconds: 20
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 8
          output: 47
          cache_read: 194178
          cache_write: 65096
          cost: 0.0906
draft: true
cost_of_delay:
  value: 29.6
  by: planner-E-0038
  at: 2026-12-11T19:21:40Z
forecast:
  duration: 37m
  delivery: 2026-12-12T10:34:00Z
  basis: "Its own forecast of 37m; 7th in the pull order with an in-progress limit of 2, behind S-0944, S-0241, S-0935, S-0946, S-0948 and S-0949."
  by: flai
  at: 2026-12-12T07:28:33Z
---
# S-0952 A testing agent and a close-out agent run where the workflow file names them, each on the harness and model the operator chose

## Goal

Build the testing agent and the close-out agent as the operator decides on the research story before this one: each a named agent of the project with its own harness, model, options, and enablement, which the workflow file names where it should run, so that a project can give testing and close-out work a different model or harness from the story's agent.

## Acceptance criteria

- [ ] The two agents exist under the names the decision gives, each with a harness, a model, options, and `enabled` in `system-flow.yaml`, set through `flai manifest set`, and listed among the project's agents that the Agents settings page and each harness's `used_by` read.
- [ ] The workflow file can name each agent where the decision says, `flai check` validates that use, and the baseline workflow file shows it.
- [ ] `flai serve` runs the agent where the workflow file names it, on its harness and model, records its run and outcome as the decision says, and runs nothing for an agent that is disabled, saying so.
- [ ] An ADR records the design as built, and `design/system/workflow.md`, `design/system/workflow-agents.md`, `docs/operators/settings.md`, and `docs/users/flai.md` describe it.

## Tasks
- T-4022 Write the ADR for the testing and close-out agents as the operator decided them
- T-4023 Give the testing and close-out agents their manifest blocks, catalog keys, and reserved names
- T-4024 Let the workflow file name the testing and close-out agents where the decision says, and validate that use
- T-4025 Run the testing or close-out agent where the workflow file names it, on its harness and model, and record its run
- T-4026 Describe the testing and close-out agents in the workflow design, the settings index, and the user guide

## Notes

This story's criteria and tasks follow the decision recorded at the end of `design/system/workflow-agents.md`; the planner revisits them once that decision is on main. The agents' pages and their tiles on the Agents settings page are each a story of their own, drafted with that decision.

### Planning

Touches, and where each came from (provisional until S-0951's decision):

- `flai/internal/manifest/manifest_roles.go`, `settings.go`, `settings_test.go`, `flai/internal/roles/roles.go`, `roles_test.go`: layout. Agent blocks of strategic roles, the `flai manifest set` catalog, and the reserved role names (T-4023).
- `flai/internal/workflow/workflow.go`, `runs.go`, `runs_test.go`, `validate.go`, `template/root/design/workflows/board.md`: layout. A state's `runs` and its validation, and the baseline workflow file (T-4024).
- `flai/internal/serve/statejob.go`, `statejob_test.go`: layout. What a state's `runs` starts (T-4025).
- `design/adrs/README.md` (T-4022), `design/system/workflow.md`, `design/system/workflow-agents.md`, `docs/operators/settings.md`, `docs/users/flai.md` (T-4026): the criteria name them.
- Left out: the hub documents `flai touches suggest` ranks first (`design/system/flai-cli.md`, `docs/users/flai-reference.md`, `docs/operators/index.md`), until the decision says a command changes.

`after`:

- S-0951: this story builds the design the operator decides at the end of `design/system/workflow-agents.md`, which S-0951 writes.
- S-0944: each new agent carries a harness by name and `enabled`, and joins `used_by`, which S-0944 defines.

Figures:

- Forecast 37m, delivery 2026-12-12T04:05:00Z: `flai forecast` as given, 116 s per unit of size over 164 done feature stories on claude-opus-5-5 in the large band, times size 19. Kept until S-0951's decision lets the planner size it again.
- Cost of delay 29.60 USD a week: `flai cod`, the 37m share of E-0038's 500 USD a week penalty over the epic's open stories' forecasts. Kept as computed.
- 2026-12-12T07:29:39Z: moved to cancelled: deferring this feature until a later time when it is clearly beneficial
