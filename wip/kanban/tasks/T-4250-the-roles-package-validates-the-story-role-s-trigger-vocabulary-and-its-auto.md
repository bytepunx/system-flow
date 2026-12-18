---
id: T-4250
type: task
nature: feature
title: The roles package validates the story role's trigger vocabulary and its auto_restarts
status: backlog
parent: S-1003
owner: alex
created: 2026-12-17T21:13:23Z
updated: 2026-12-17T23:07:25Z
transitions: []
stream: S-1003
tags: [cli]
touches: [flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/check/roles_test.go]
---
# T-4250 The roles package validates the story role's trigger vocabulary and its auto_restarts

## Work

Add the story role's `trigger` entries the ADR names (the pull, a thread answered, a message, a send back, a restart with work left) and its `auto_restarts`, with a judge that says whether an entry admits a start, beside `Trigger.Holds` in `conditions.go`. Report `roles.file` for an unknown entry or a negative count. Waits for no task.

## Done when

- Tests cover each entry, an unknown one, and `auto_restarts`.

## Notes
