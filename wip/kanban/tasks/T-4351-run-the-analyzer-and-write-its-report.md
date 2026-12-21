---
id: T-4351
type: task
nature: improvement
title: Run the analyzer and write its report
status: in-progress
parent: S-1025
owner: alex
created: 2026-12-21T06:00:06Z
updated: 2026-12-21T07:48:29Z
transitions:
  - to: ready
    at: 2026-12-21T07:48:29Z
    by: system-flow
  - to: in-progress
    at: 2026-12-21T07:48:29Z
    by: system-flow
stream: S-1025
tags: []
---
# T-4351 Run the analyzer and write its report

## Work

Run the role `analyzer` with this prompt:

> Analyze this project with the focus "": bottlenecks, intent, or risk, and all three when the focus is empty. Write one report under design/analysis, and file or bump an issue for each actionable finding, linked from the report.

## Done when

The role's run ends with its work done.

## Notes
