---
id: T-4238
type: task
nature: feature
title: No role's files may name the story role or a sub-agent role file
status: backlog
parent: S-1000
owner: alex
created: 2026-12-17T21:12:19Z
updated: 2026-12-17T21:12:19Z
transitions: []
stream: S-1000
tags: [cli]
touches: [flai/internal/roles/roles.go, flai/internal/roles/roles_test.go]
---
# T-4238 No role's files may name the story role or a sub-agent role file

## Work

Confirm that the `files` check in `flai/internal/roles/roles.go` refuses `{design}/workflows/` and every folder holding it for every role, the story role and the sub-agent roles included, and add what the ADR adds. Test each. Waits for no task.

## Done when

- `flai check` reports `roles.file` for a role whose `files` names the roles folder or a file in it, and `roles_test.go` covers it.

## Notes
