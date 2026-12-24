---
id: T-4412
type: task
nature: improvement
title: The dashboard user guide says what a refusal shows and what its buttons do
status: backlog
parent: S-1036
owner: alex
created: 2026-12-23T03:55:48Z
updated: 2026-12-23T04:09:11Z
transitions: []
stream: S-1036
tags: [docs]
touches: [docs/users/flaiover.md, design/system/flaiover-dashboard.md]
after: [T-4409, T-4410, T-4411]
---
# T-4412 The dashboard user guide says what a refusal shows and what its buttons do

## Work

Criterion 5, docs. It waits for T-4409, T-4410, and T-4411, whose pages it describes.

- `docs/users/flaiover.md`: where it tells the operator to run `flai serve enable <action>` after a refusal, say the page shows **Turn on**. Describe **Accept again**, **Upgrade flai**, and **Reload**, and that Ops › Tests shows a failed run's output.

## Done when

- The guide says what the pages do.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
