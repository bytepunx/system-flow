---
id: T-4233
type: task
nature: feature
title: flai role list, show, and definition cover the story role
status: backlog
parent: S-0999
owner: alex
created: 2026-12-17T21:11:58Z
updated: 2026-12-17T22:33:06Z
transitions: []
stream: S-0999
tags: [cli]
touches: [flai/cmd/role.go, flai/cmd/role_test.go, docs/users/flai-reference.md]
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
          input: 2
          output: 18
          cache_read: 69783
          cache_write: 22357
          cost: 0.0335
---
# T-4233 flai role list, show, and definition cover the story role

## Work

Make `newRoleListCmd` and `newRoleShowCmd` in `flai/cmd/role.go` list the story role with its situations, and `newRoleDefinitionCmd` print its definition, from the project's file or the baseline. Waits for no task: it reads the story role S-0998 parses, and shares no path with the additions.

## Done when

- `flai role list`, `flai role show story`, and `flai role definition story` print the story role, and `role_test.go` covers each.

## Notes
