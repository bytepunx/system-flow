---
id: T-4228
type: task
nature: feature
title: The roles package parses and checks a story role file, its situations, and its template fields
status: backlog
parent: S-0998
owner: alex
created: 2026-12-17T21:07:58Z
updated: 2026-12-17T22:25:34Z
transitions: []
stream: S-0998
tags: [cli]
touches: [flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/check/check_roles.go]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 20
          cache_read: 70631
          cache_write: 22557
          cost: 0.0339
---
# T-4228 The roles package parses and checks a story role file, its situations, and its template fields

## Work

Add the story role to `flai/internal/roles`: its front matter as the ADR fixes it, the situations and their templates, and the fields struct they render over, modelled on `StartFields` and `RenderStart` in `start.go`. Let a built-in file use `role: story`, which `ReservedRoles` refuses today. Validate each template as `ValidateStart` does, over empty and full fields, and report `roles.file` from `check_roles.go` for a template that does not parse or names an unknown field or situation. Waits for no task: it shares no path with the golden test.

## Done when

- Tests parse a valid story role and render each situation, and refuse one with a bad template, an unknown field, and an unknown situation.
- `flai check` reports `roles.file` on such a file.

## Notes

- Planner (planner-S-0998): `roles.Load` reads every `.md` in `design/workflows/roles/` but the README, and its callers (`flai/internal/serve/role*.go`, `flai/internal/hostapi`, `flai/cmd/role.go`, `flai/cmd/guard.go`, `flai/internal/context/strategic.go`) treat each as a strategic role. Have `Load` set the story role's file aside, and read it with its own function in `story.go`, so `story.md` in the folder gets no trigger, no generated definition, and no `roles.reserved` error, and those callers need no change. A test in `roles_test.go` holds `Load` free of it.
