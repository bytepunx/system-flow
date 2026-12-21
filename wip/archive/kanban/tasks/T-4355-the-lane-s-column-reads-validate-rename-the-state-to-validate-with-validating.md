---
id: T-4355
type: task
nature: remediation
title: "The lane's column reads validate: rename the state to validate with validating as its alias, or set only its title, as TH-1563 settles"
status: done
parent: S-1026
owner: alex
created: 2026-12-21T08:05:25Z
updated: 2026-12-21T09:02:18Z
transitions:
  - to: ready
    at: 2026-12-21T08:42:00Z
    by: agent-S-1026
  - to: in-progress
    at: 2026-12-21T08:42:00Z
    by: agent-S-1026
  - to: done
    at: 2026-12-21T09:02:18Z
    by: agent-S-1026
stream: S-1026
tags: [workflow, template, lane]
touches: [design/workflows/board.md, template/root/design/workflows/board.md, wip/kanban/board.md, template/root/wip/kanban/board.md.tmpl, template/CHANGELOG.md, design/system/workflow.md, docs/users/flaiover.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/runbooks/change-the-board.md, flai/internal/workflow/baseline_test.go, flai/internal/workflow/lane_test.go, flai/cmd/lane_template_test.go, flai/cmd/suites_e2e_test.go, design/components/flaiover/src/lib/components/BoardCard.examples.json, design/system/flaiover-dashboard.md, flai/cmd/workflow_e2e_test.go, flai/internal/serve/suites_e2e_test.go, flai/internal/upgrade/upgrade_test.go]
usage:
  source: log
  seconds: 1218
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 26
      output: 9937
      cache_read: 1498704
      cache_write: 81165
      cost: 1.1479
  strategic:
    - kind: orchestrator
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 15
          cache_read: 64550
          cache_write: 22951
          cost: 0.0325
---
# T-4355 The lane's column reads validate: rename the state to validate with validating as its alias, or set only its title, as TH-1563 settles

## Work

Criterion 1: the lane `{name: validating, title: Validating, ...}` in `design/workflows/board.md` and `template/root/design/workflows/board.md` must read `validate`. The dashboard draws a column's title, else its name (`laneTitle` in `flaiover/src/lib/lanes.ts`). Every other state has no title, so its column shows its lowercase name.

Read TH-1563 first. Do the work its answer gives. If it is unanswered when you reach this task, it holds the story's move to review (`no-open-question`), so do the other tasks first.

Rename (recommended on TH-1563, by the planner and the orchestrator):

- In both board files, make the state `{name: validate, aliases: [validating], ...}` with no title. Rename it in every transition that names it: `from`, `to`, and the `[review, validating]` list. The alias keeps valid every item whose history says `to: validating` (S-1024 and 11 archived ones), as ADR-0301 §6 provides. It also keeps `flai move <id> validating` working.
- Rename the WIP limit key `validating: 1` to `validate: 1` in `wip/kanban/board.md` and `template/root/wip/kanban/board.md.tmpl`.
- Update the prose that names the state, its title, or a command with it, such as `flai board limit validating <n>`:
  - each board file's body;
  - `design/system/workflow.md` (the WIP table, the lane's table, and the template section);
  - `docs/users/flaiover.md` (the column called **Validating**, and `in line for validating`);
  - `docs/users/flai.md`, `docs/users/flai-reference.md`, and `docs/operators/runbooks/change-the-board.md`.
  Keep "the validating lane" where it names the concept, as Go messages and accepted ADRs do. Leave accepted ADRs, archived items, and test fixtures such as `flai/internal/workflow/testdata/validating-board.md` unchanged.
- Add a line under the template's next release in `template/CHANGELOG.md`.

Title only (if TH-1563 says so): set `title: validate` in both board files, keep the name, and update the prose that quotes the title.

Either way:

- Run `flai check --strict` on the main checkout's items with the new board. It must report no item whose status or history names an unknown state.
- Run the flai tests that read the template's board or this repository's board, such as `flai/internal/workflow` and `flai/internal/upgrade`, and widen this task's touches to any test you change.
- The story changes the workflow file, so the operator alone approves it, and the lane lands it on that approval (ADR-0394 §4).

Waits for no task.

## Done when

- The lane's column on the dashboard's board reads `validate`, in this repository and in a project made from the template.
- With the rename: `flai move <id> validate` and `flai board limit validate <n>` work, `validating` still resolves through the alias, and `flai check --strict` passes.
- No document outside accepted ADRs, archived items, and test fixtures still gives the state's old name or title as current.
- `flai test` passes on every file this task touches.

## Notes
