---
id: T-4228
type: task
nature: feature
title: The roles package parses and checks a story role file, its situations, and its template fields
status: in-progress
parent: S-0998
owner: alex
created: 2026-12-17T21:07:58Z
updated: 2027-01-02T12:59:55Z
transitions:
  - to: ready
    at: 2027-01-02T12:59:54Z
    by: agent-S-0998
  - to: in-progress
    at: 2027-01-02T12:59:55Z
    by: agent-S-0998
stream: S-0998
tags: [cli]
touches: [flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go, flai/internal/workitem/front-matter-fields.txt]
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

Add the story role to `flai/internal/roles`: its front matter as the ADR fixes it, the situations and their templates, and the fields struct they render over, modelled on `StartFields` and `RenderStart` in `start.go`. Let a built-in file use `role: story`, which `ReservedRoles` refuses today. Make `roles.Load` set the story role's file aside, and read it with a function of its own in `story.go`. Validate each template as `ValidateStart` does, over empty and full fields, and report `roles.file` from `check_roles.go` for a template that does not parse or names an unknown field or situation. Waits for no task: it shares no path with the golden test.

## Done when

- Tests parse a valid story role and render each situation, and refuse one with a bad template, an unknown field, and an unknown situation.
- Tests cover a project with no `story.md`, for which the reader says there is none, so that its caller takes the baseline, and one whose file cannot be read, which is an error that names it.
- A test shows `roles.Load` does not return the story role.
- `flai check` reports `roles.file` on a file that breaks the format.

## Notes

- Planner (planner-S-0998): `roles.Load` reads every `.md` in `design/workflows/roles/` but the README, and its callers (`flai/internal/serve/role*.go`, `flai/internal/hostapi`, `flai/cmd/role.go`, `flai/cmd/guard.go`, `flai/internal/context/strategic.go`) treat each as a strategic role. Have `Load` set the story role's file aside, and read it with its own function in `story.go`, so `story.md` in the folder gets no trigger, no generated definition, and no `roles.reserved` error, and those callers need no change. A test in `roles_test.go` holds `Load` free of it.
- Planner (planner-E-0040, 2027-01-02), as confirmed on TH-1536 for S-0997's ADR, which has the last word:
  - **A name this flai does not know** does not refuse the file. The reader gives the role and the names it passed over, for the caller to warn of, and `flai check` still reports `roles.file`. A grant or a trigger with an unknown name or condition is dropped whole. Any other fault refuses the file as before. Test each.
  - **The field names** go in `flai/internal/workitem/front-matter-fields.txt`, with a test that holds the list equal to the parser, as the workflow file's are. The file is now among the touches.
- The strategic roles are seven since S-1134, with the delegate.
