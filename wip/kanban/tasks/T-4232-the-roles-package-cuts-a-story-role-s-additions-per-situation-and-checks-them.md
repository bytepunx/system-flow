---
id: T-4232
type: task
nature: feature
title: The roles package cuts a story role's additions per situation and checks them
status: backlog
parent: S-0999
owner: alex
created: 2026-12-17T21:11:56Z
updated: 2026-12-29T22:28:14Z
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
- Planner (planner-S-0999, 2026-12-29):
  - Test the body too: it leaves every situation's addition out, and keeps text under any other heading (criterion 1's second half). That proves for T-4233 that an addition stays out of the definition, whichever of the two tasks lands first.
  - An unknown situation can be reported only when its heading is recognizable as a situation's, by a fixed prefix such as `### Start prompt: <situation>`. Under a bare `### <situation>`, a misspelled one reads as any other heading, whose text joins the body. S-0997's ADR names the heading.
  - T-4651 of S-0998 sends the project's file to a container's start in the start request, as JSON. `Role.StartAdditions` is tagged `json:"-"`. If the request carries the parsed role and not the file's text, the field that holds the additions needs a JSON name, or a container's prompt loses them.
