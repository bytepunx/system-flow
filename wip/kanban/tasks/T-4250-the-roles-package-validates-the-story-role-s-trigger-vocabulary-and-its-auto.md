---
id: T-4250
type: task
nature: feature
title: The roles package validates the story role's trigger vocabulary and its auto_restarts
status: backlog
parent: S-1003
owner: alex
created: 2026-12-17T21:13:23Z
updated: 2027-01-02T09:10:18Z
transitions: []
stream: S-1003
tags: [cli]
touches: [flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/check/roles_test.go, flai/internal/workitem/front-matter-fields.txt]
---
# T-4250 The roles package validates the story role's trigger vocabulary and its auto_restarts

## Work

Add the story role's `trigger` entries the ADR names (the pull, a thread answered, a message, a send back, a restart with work left, and, as the ADR settles them, a reply on any other thread on the story, ADR-0407 §3, and a rebase that stopped while the story waits in review, ADR-0401 §3) and its `auto_restarts`, with a judge that says whether an entry admits a start, beside `Trigger.Holds` in `conditions.go`. Report `roles.file` for an unknown entry or a negative count. Waits for no task.

## Done when

- Tests cover each entry, an unknown one, an empty `trigger`, and `auto_restarts` given, left out, 0, and negative.

## Notes
- Planner (planner-E-0040, 2027-01-02):
  - `trigger` and `auto_restarts` go in `flai/internal/workitem/front-matter-fields.txt`, now among the touches, as confirmed on TH-1536 unless S-0997's ADR decides otherwise. An entry this flai does not know starts nothing, and the other entries still hold.
  - Two starts came since the Work was written: a send back with no thread (ADR-0432), and an act that is done on a resolved thread (ADR-0436). Neither needs an entry of its own unless the ADR gives it one. T-4252's Notes say where each goes.
