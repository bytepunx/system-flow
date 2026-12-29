---
id: T-4232
type: task
nature: feature
title: The roles package cuts a story role's additions per situation and checks them
status: backlog
parent: S-0999
owner: alex
created: 2026-12-17T21:11:56Z
updated: 2026-12-29T21:18:38Z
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
      seconds: 10
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 6
          output: 35
          cache_read: 177070
          cache_write: 44505
          cost: 0.0817
---
# T-4232 The roles package cuts a story role's additions per situation and checks them

## Work

Cut the text under each situation's heading in `## Project additions` of `story.md`, as the ADR names the headings, the way `cutStart` in `start.go` cuts a strategic role's `### Start prompt`; text outside such a heading stays in the body. Validate each addition over empty and full fields, and report `roles.file` for one that does not parse or names an unknown field or situation. Waits for no task.

## Done when

- Tests cut and render an addition for each situation, and refuse one that does not parse, one that names an unknown field, and one under a heading that names an unknown situation.
- A test shows a file with no additions gives none.

## Notes

- Re-planned by planner-S-0999 on 2026-12-23, touches and `after` unchanged. The story role's body, as S-0998's parser returns it, leaves the situations' additions out once they are cut: T-4233 builds `flai role definition story`'s prompt from that body, and T-4234 appends each addition to its situation's prompt alone.
