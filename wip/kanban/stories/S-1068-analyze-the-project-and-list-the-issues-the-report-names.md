---
id: S-1068
type: story
nature: improvement
title: Analyze the project and list the issues the report names
status: ready
owner: alex
created: 2026-12-28T06:00:10Z
updated: 2026-12-28T06:00:13Z
transitions:
  - to: ready
    at: 2026-12-28T06:00:13Z
    by: flai-serve
tags: []
touches: [wip/kanban/stories/S-1068-analyze-the-project-and-list-the-issues-the-report-names.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
      config:
        effort: medium
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 29
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 6
          output: 43
          cache_read: 221066
          cache_write: 48174
          cost: 0.3365
        - model: claude-sonnet-5-6
          input: 4
          output: 23
          cache_read: 111938
          cache_write: 41373
          cost: 0.0799
formula: analysis-cadence
---
# S-1068 Analyze the project and list the issues the report names

## Goal

Run the analyzer on its focus, or on all three, and list the open issues its report names, for the operator to choose stories from at acceptance.

## Acceptance criteria

- [ ] Run the analyzer and write its report
- [ ] List the open issues the analyzer's report names

## Tasks
- T-4551 Run the analyzer and write its report
- T-4552 List the open issues the analyzer's report names

## Notes

Made by `flai formula run analysis-cadence` from `design/workflows/formulas/analysis-cadence.md`, with the inputs `focus=`.
