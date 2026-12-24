---
id: T-4422
type: task
nature: improvement
title: The dashboard user guide says what the upgrade notice shows and what Upgrade flai does
status: backlog
parent: S-1038
owner: alex
created: 2026-12-23T03:57:41Z
updated: 2026-12-23T04:09:53Z
transitions: []
stream: S-1038
tags: [docs]
touches: [docs/users/flaiover.md, design/system/flaiover-dashboard.md]
after: [T-4419, T-4420, T-4421]
---
# T-4422 The dashboard user guide says what the upgrade notice shows and what Upgrade flai does

## Work

Criterion 5, docs. It waits for T-4419, T-4420, and T-4421, whose pages it describes.

- `docs/users/flaiover.md`: where it tells the operator to upgrade flai on the host from a page, say the page shows **Upgrade flai**, which follows the upgrade and then offers **Reload**. Say that the charts page edits a forecast in place.

## Done when

- The guide says what the pages do.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
