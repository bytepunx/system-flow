---
id: T-4140
type: task
nature: improvement
title: "State the principle in overview.md § Principles and near the opening of flaiover-dashboard.md"
status: backlog
parent: S-0977
owner: alex
created: 2026-12-16T16:05:18Z
updated: 2026-12-16T16:05:18Z
transitions: []
stream: S-0977
tags: [docs]
touches: [design/system/overview.md, design/system/flaiover-dashboard.md]
after: [T-4137]
---
# T-4140 State the principle in overview.md § Principles and near the opening of flaiover-dashboard.md

## Work

Waits for T-4137: both documents link the ADR it writes.

For criterion 2:

- `design/system/overview.md` § Principles: add one bullet in the list's own style, a bold short name and then a sentence or two, such as **The operator works through flaiover.** Say that what the operator does is streamlined into the dashboard over time, that each need for a shell is friction to record and remove, and link the ADR. Bump `updated`.
- `design/system/flaiover-dashboard.md`: near its opening, after the first paragraph, say what the principle means for a new feature: the operator can use it from the dashboard, or the design says why not. Link the ADR. Change nothing further down; the file is large and other stories write in it. Bump `updated`.

Leave `template/root/design/system/overview.md.tmpl` alone: it describes the project made from the template, not system-flow.

## Done when

- `design/system/overview.md` § Principles lists the principle in its style and links the ADR.
- `design/system/flaiover-dashboard.md` says near its opening that a new feature is usable from the dashboard or its design says why not, and links the ADR.
- `flai check --strict` and the markdown lint pass on both.

## Notes
