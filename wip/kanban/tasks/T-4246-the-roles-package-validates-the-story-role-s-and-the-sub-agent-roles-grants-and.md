---
id: T-4246
type: task
nature: feature
title: The roles package validates the story role's and the sub-agent roles' grants, and the floor no file loosens
status: backlog
parent: S-1002
owner: alex
created: 2026-12-17T21:13:01Z
updated: 2026-12-29T21:19:13Z
transitions: []
stream: S-1002
tags: [cli]
touches: [flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go]
---
# T-4246 The roles package validates the story role's and the sub-agent roles' grants, and the floor no file loosens

## Work

Validate the story role's and each sub-agent role's `tools`, `commands`, and `files` as `checker.grant` does a strategic role's, with any conditions the ADR adds for them. Write the floor the ADR settles as `Never` rows in `conditions.go`, so `flai check` reports `roles.grant` for a file that names a floor call: acceptance, push and publish, protected paths, writes under `.claude/` while `auto-approve` is off, kluster outside its tools, the shared paths, `flai criteria waive` and `unwaive` (ADR-0379), the host's configuration, and a sub-agent's changes to items, threads, conversations, and history. Waits for no task.

## Done when

- `roles_test.go` and `conditions_test.go` cover a valid grant, each floor call, and an unknown condition.

## Notes
