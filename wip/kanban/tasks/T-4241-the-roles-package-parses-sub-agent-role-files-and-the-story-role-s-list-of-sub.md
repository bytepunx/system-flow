---
id: T-4241
type: task
nature: feature
title: The roles package parses sub-agent role files and the story role's list of sub-agents, and checks them
status: backlog
parent: S-1001
owner: alex
created: 2026-12-17T21:12:34Z
updated: 2027-01-02T09:09:52Z
transitions: []
stream: S-1001
tags: [cli]
touches: [flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go, flai/internal/workitem/front-matter-fields.txt]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 9
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 5
          output: 34
          cache_read: 163558
          cache_write: 35369
          cost: 0.0735
---
# T-4241 The roles package parses sub-agent role files and the story role's list of sub-agents, and checks them

## Work

Parse a sub-agent role file in the ADR's format: `role: explore` or `verify` for the built-in ones, which `ReservedRoles` refuses today, and a project's own sub-agent roles as the ADR allows; its `definition` fields; and its body. Make `Load` set the sub-agent roles aside from the strategic roles, as S-0998 sets the story role aside, so that `explore.md` and `verify.md` in `design/workflows/roles/` get no trigger, no strategic start, and no `roles.reserved` error, and the callers of `Load` and `Baseline` need no change. Add the story role's list of the sub-agents it may hand work to. Report `roles.file` and `roles.definition` from `check_roles.go` for a file that breaks the rules, or a list that names a sub-agent no file defines. Waits for no task.

## Done when

- Tests parse valid sub-agent role files and a story role's list, and refuse each broken case.
- A test covers a project with neither `explore.md` nor `verify.md`, for which the reader says there is none, so that its caller takes the baseline.
- A test shows `Load` returns no sub-agent role among the strategic roles.

## Notes
- Planner (planner-E-0040, 2027-01-02): the fields this task adds go in `flai/internal/workitem/front-matter-fields.txt`, as confirmed on TH-1536, unless S-0997's ADR decides otherwise. A name in them that this flai does not know is passed over as S-0998's reader does.
