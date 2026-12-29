---
id: T-4237
type: task
nature: feature
title: flai upgrade treats the story role and sub-agent role files as the ADR decides
status: backlog
parent: S-1000
owner: alex
created: 2026-12-17T21:12:16Z
updated: 2026-12-29T22:47:14Z
transitions: []
stream: S-1000
tags: [cli, template]
touches: [flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go, flai/cmd/upgrade_diff.go, flai/cmd/upgrade_diff_test.go, docs/users/flai-reference.md]
after: [T-4236]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 11
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 6
          output: 39
          cache_read: 198688
          cache_write: 54712
          cost: 0.0945
---
# T-4237 flai upgrade treats the story role and sub-agent role files as the ADR decides

## Work

In `flai/internal/upgrade/upgrade.go`, class the story role and sub-agent role files as the ADR decides. On the recommended answer, add them to `kept()` beside the board's file, so `Compute` adds each when missing, keeps it afterwards, and `Describe` says when the template's baseline moved. Otherwise extend the marker merge. Read the files from T-4236's helper in `flai/internal/workflow/operatoronly.go`, so that upgrade and acceptance name the same ones. Waits for T-4236, whose helper it reads.

## Done when

- `upgrade_test.go` covers a missing file, an unchanged one, one the project changed, and one whose baseline moved.

## Notes

- Planner-S-1000, second revisit: `after` is now T-4236, as proposed on TH-1532 and agreed there by the orchestrator. The helper is read, not changed, so it is not among this task's touches.
- Planner-S-1000, 2026-12-29:
  - Upgrade keeps only the board's file, `story.md`, `explore.md`, and `verify.md`. If the ADR holds every file under `design/workflows/` for the operator's acceptance, do not read that wider list here: upgrade would then stop merging the strategic roles' files, the READMEs, and the formulas. Read the helper's list of kept files.
  - `kept()` returns one path, which `Compute` and `Relock` compare with. In `Compute`, `migrated` and `gained` read that path as a board. Call them for the board's file alone.
  - `flai upgrade diff` says of every kept file "the upgrade never writes the board's workflow file (ADR-0307 §4)" (`flai/cmd/upgrade_diff.go`). It must name the file it is about. That file and its test are now among the touches.
  - The help of `flai upgrade diff` names the board's file as the one the upgrade never writes. Add the new files and generate `docs/users/flai-reference.md` again, which carries it. The reference is now among the touches.
  - The template may not ship the three files yet when this runs, since S-0998 and S-1001 add them. The tests render them from a template of their own, as `TestUpgradeDiffShowsTheKeptWorkflowFile` does for the board.
