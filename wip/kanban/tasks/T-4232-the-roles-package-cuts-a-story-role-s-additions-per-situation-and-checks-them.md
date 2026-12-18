---
id: T-4232
type: task
nature: feature
title: The roles package cuts a story role's additions per situation and checks them
status: backlog
parent: S-0999
owner: alex
created: 2026-12-17T21:11:56Z
updated: 2026-12-17T22:33:05Z
transitions: []
stream: S-0999
tags: [cli]
touches: [flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/roles/start.go, flai/internal/roles/start_test.go, flai/internal/check/roles_test.go]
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
          output: 18
          cache_read: 69784
          cache_write: 22357
          cost: 0.0335
---
# T-4232 The roles package cuts a story role's additions per situation and checks them

## Work

Cut the text under each situation's heading in `## Project additions` of `story.md`, as the ADR names the headings, the way `cutStart` in `start.go` cuts a strategic role's `### Start prompt`; text outside such a heading stays in the body. Validate each addition over empty and full fields, and report `roles.file` for one that does not parse or names an unknown field or situation. Waits for no task.

## Done when

- Tests cut and render an addition for each situation, and refuse a bad one.

## Notes
