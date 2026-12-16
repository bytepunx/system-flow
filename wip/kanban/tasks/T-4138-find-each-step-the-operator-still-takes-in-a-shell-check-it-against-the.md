---
id: T-4138
type: task
nature: research
title: Find each step the operator still takes in a shell, check it against the dashboard, and file each gap as an issue
status: in-progress
parent: S-0977
owner: alex
created: 2026-12-16T16:05:01Z
updated: 2026-12-16T16:15:42Z
transitions:
  - to: ready
    at: 2026-12-16T16:15:42Z
    by: agent-S-0977
  - to: in-progress
    at: 2026-12-16T16:15:42Z
    by: agent-S-0977
stream: S-0977
tags: [docs]
touches: [design/issues/summary.md]
---
# T-4138 Find each step the operator still takes in a shell, check it against the dashboard, and file each gap as an issue

## Work

Waits for nothing: it reads the documents and the dashboard as they are, and runs beside T-4137.

Find each step an operator takes on the host in a shell, for criterion 5. Hand the wide search to the explorer. Look in:

- `docs/operators/index.md`, its runbooks under `docs/operators/runbooks/`, and `docs/operators/settings.md`. Search for `in a shell`, `flai serve enable`, `flai serve notify set`, `flai serve import add`, and each command a section tells the operator to run.
- First install, `flai serve notify set`, and the strategic agents' settings, which the story's `### For the planner` names.
- The kluster table under `What stays outside the dashboard` in `docs/operators/index.md`, the pattern the list follows.

Check each step against the dashboard before you count it: `design/system/flaiover-dashboard.md` and the pages under `flaiover/src/routes/`. Some steps are named as shell steps in one guide and have a dashboard page in another. Leave out a step the dashboard already does, and note the guide that still sends the operator to a shell for it.

For each step that remains, find the reason a document gives for it, with the decision behind it, such as ADR-0039 for turning `settings` on. For each step no document gives a reason for, file an issue with `flai issue new`, class `efficiency`, or bump the open issue that records it already. Open no story: the operator chooses which issues become stories.

Record the result in this task's `## Notes` as one table: the step, where it is documented, the dashboard page if any, and the reason with its decision or the issue's ID. T-4139 writes the list from it.

## Done when

- Every shell step in the operator guide, its runbooks, and its settings index is in the table, or left out with the dashboard page that does it.
- Each step in the table names a documented reason with its decision, or an open issue.
- Each issue filed or bumped is under `design/issues/`, and `design/issues/summary.md` lists it.

## Notes
