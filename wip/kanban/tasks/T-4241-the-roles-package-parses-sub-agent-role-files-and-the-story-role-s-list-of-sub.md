---
id: T-4241
type: task
nature: feature
title: The roles package parses sub-agent role files and the story role's list of sub-agents, and checks them
status: backlog
parent: S-1001
owner: alex
created: 2026-12-17T21:12:34Z
updated: 2026-12-17T22:50:35Z
transitions: []
stream: S-1001
tags: [cli]
touches: [flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go]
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
          output: 14
          cache_read: 62782
          cache_write: 17925
          cost: 0.0294
---
# T-4241 The roles package parses sub-agent role files and the story role's list of sub-agents, and checks them

## Work

Parse a sub-agent role file in the ADR's format: `role: explore` or `verify` for the built-in ones, which `ReservedRoles` refuses today, and a project's own sub-agent roles as the ADR allows; its `definition` fields; and its body. Add the story role's list of the sub-agents it may hand work to. Report `roles.file` and `roles.definition` from `check_roles.go` for a file that breaks the rules, or a list that names a sub-agent no file defines. Waits for no task.

## Done when

- Tests parse valid sub-agent role files and a story role's list, and refuse each broken case.

## Notes
