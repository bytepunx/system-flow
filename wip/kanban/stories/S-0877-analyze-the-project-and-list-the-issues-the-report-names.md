---
id: S-0877
type: story
nature: improvement
title: Analyze the project and list the issues the report names
status: ready
owner: alex
created: 2026-12-07T06:00:55Z
updated: 2026-12-07T06:00:56Z
transitions:
  - to: ready
    at: 2026-12-07T06:00:56Z
    by: flai-serve
tags: []
touches: [wip/kanban/stories/S-0877-analyze-the-project-and-list-the-issues-the-report-names.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
formula: analysis-cadence
---
# S-0877 Analyze the project and list the issues the report names

## Goal

Run the analyzer on its focus, or on all three, and list the open issues its report names, for the operator to choose stories from at acceptance.

## Acceptance criteria

- [ ] Run the analyzer and write its report
- [ ] List the open issues the analyzer's report names

## Tasks
- T-3727 Run the analyzer and write its report
- T-3728 List the open issues the analyzer's report names

## Notes

Made by `flai formula run analysis-cadence` from `design/workflows/formulas/analysis-cadence.md`, with the inputs `focus=`.
