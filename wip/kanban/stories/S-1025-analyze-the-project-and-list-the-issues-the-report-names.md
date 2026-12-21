---
id: S-1025
type: story
nature: improvement
title: Analyze the project and list the issues the report names
status: in-progress
owner: alex
created: 2026-12-21T06:00:06Z
updated: 2026-12-21T07:48:00Z
transitions:
  - to: ready
    at: 2026-12-21T06:00:08Z
    by: flai-serve
  - to: in-progress
    at: 2026-12-21T07:48:00Z
    by: agent-S-1025
tags: []
touches: [wip/kanban/stories/S-1025-analyze-the-project-and-list-the-issues-the-report-names.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
formula: analysis-cadence
---
# S-1025 Analyze the project and list the issues the report names

## Goal

Run the analyzer on its focus, or on all three, and list the open issues its report names, for the operator to choose stories from at acceptance.

## Acceptance criteria

- [ ] Run the analyzer and write its report
- [ ] List the open issues the analyzer's report names

## Tasks
- T-4351 Run the analyzer and write its report
- T-4352 List the open issues the analyzer's report names

## Notes

Made by `flai formula run analysis-cadence` from `design/workflows/formulas/analysis-cadence.md`, with the inputs `focus=`.
