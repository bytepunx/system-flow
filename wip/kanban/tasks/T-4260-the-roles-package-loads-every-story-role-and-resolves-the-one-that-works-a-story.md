---
id: T-4260
type: task
nature: feature
title: The roles package loads every story role and resolves the one that works a story
status: backlog
parent: S-1005
owner: alex
created: 2026-12-17T21:14:06Z
updated: 2026-12-29T21:34:38Z
transitions: []
stream: S-1005
tags: [cli]
touches: [flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go]
after: [T-4259]
---
# T-4260 The roles package loads every story role and resolves the one that works a story

## Work

Load every role file with `role: story` and give each the story role's rules. Resolve a story's role from its own field, then its epic's, then the manifest's mapping, then `story`, as the ADR orders them. Report `roles.file` for a story, epic, or mapping that names a role no file defines. Waits for T-4259, whose field and mapping it reads.

## Done when

- Tests cover each level of the resolution, each unknown name, and a second story role whose file does not parse, which is reported and resolves to no other role in its place.

## Notes

- Re-plan by planner-S-1005: `flai/internal/check/check_roles.go` and `flai/internal/check/roles_test.go` added. `flai check` reports `roles.file` there. The check for an unknown role named by a story, an epic, or the mapping belongs there too.
- Planner (planner-S-1005, 2026-12-29): report an unknown role on an open story or epic only. A done, cancelled, or archived one keeps the role it was worked with, and a project may remove that role's file later.
