---
id: T-4237
type: task
nature: feature
title: flai upgrade treats the story role and sub-agent role files as the ADR decides
status: backlog
parent: S-1000
owner: alex
created: 2026-12-17T21:12:16Z
updated: 2026-12-23T01:12:10Z
transitions: []
stream: S-1000
tags: [cli, template]
touches: [flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go]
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

In `flai/internal/upgrade/upgrade.go`, class the story role and sub-agent role files as the ADR decides. On the recommended answer, add them to `kept()` beside the board's file, so `Compute` adds each when missing, keeps it afterwards, and `Describe` says when the template's baseline moved. Otherwise extend the marker merge. Waits for no task.

## Done when

- `upgrade_test.go` covers a missing file, an unchanged one, one the project changed, and one whose baseline moved.

## Notes

- Planner-S-1000, second revisit: `after` is now T-4236, as proposed on TH-1532 and agreed there by the orchestrator. Read the files from T-4236's helper in `flai/internal/workflow/operatoronly.go` rather than spelling them here, so that upgrade and acceptance cannot name different files. The helper is read, not changed, so it is not among this task's touches. This supersedes "Waits for no task" in Work.
