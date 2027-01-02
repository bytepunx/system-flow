---
id: T-4240
type: task
nature: feature
title: template.md, flai-cli.md, and the user guide say how upgrade and acceptance treat the story role and sub-agent role files
status: backlog
parent: S-1000
owner: alex
created: 2026-12-17T21:12:27Z
updated: 2027-01-02T09:09:51Z
transitions: []
stream: S-1000
tags: [cli, template]
touches: [design/system/template.md, design/system/flai-cli.md, docs/users/flai.md, design/system/workflow.md, design/workflows/README.md, template/root/design/workflows/README.md, template/CHANGELOG.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/system/strategic-agents.md]
after: [T-4237, T-4238, T-4239, T-4652]
---
# T-4240 template.md, flai-cli.md, and the user guide say how upgrade and acceptance treat the story role and sub-agent role files

## Work

Say in `design/system/template.md` § Upgrading a project how `flai upgrade` treats the files, in `design/system/flai-cli.md` § The acceptance gate that a story changing them is the operator's to accept, and the same for users in `docs/users/flai.md`. Waits for T-4237, T-4238, and T-4239, the last of the tasks whose rules the text describes; T-4239 follows T-4236.

## Done when

- The documents describe what the story built, and the markdown lint and `flai check --strict` pass.

## Notes

- Planner-S-1000, 2026-12-29:
  - `design/system/workflow.md` states the operator-only rule for the board's file three times: under the workflow file, in the lane's `Who approves` row, and under Approvals. It is now among the touches.
  - `docs/users/flai.md` states it under the acceptance, in the tables of the blocker and queue kinds `workflow_file`, and under the upgrade, which calls the board's file "the one exception". `template.md` calls it "the one rendered path".
  - `design/workflows/README.md` and its template copy name `board.md` as the file only the operator accepts a change to. Name the new files there too, with a line for the template's copy under `## Unreleased` in `template/CHANGELOG.md`. The two copies differ already, so edit each in its own words. All three are now among the touches.
  - `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md` say the board's file saves only on a story's branch and is read-only on main in the editor. T-4239 makes that true of the new files, so say so here. T-4652 changes other sentences of the same two documents, what the review page's box lists, so this task now waits for it too.
- Planner (planner-E-0040, 2027-01-02): `design/system/strategic-agents.md` § What stays the operator's lists the board's workflow file as one the operator alone accepts, whatever the delegate agreed to. Add the new files there. It is now among the touches.
