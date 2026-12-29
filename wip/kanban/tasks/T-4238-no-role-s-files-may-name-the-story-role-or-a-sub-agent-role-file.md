---
id: T-4238
type: task
nature: feature
title: No role's files may name the story role or a sub-agent role file
status: backlog
parent: S-1000
owner: alex
created: 2026-12-17T21:12:19Z
updated: 2026-12-29T22:36:47Z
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

- Planner-S-1000, 2026-12-29: `checker.folder` already refuses the workflows folder, a folder in it, and a folder holding it, and `roles_test.go` tests the three on `analyzer.md`. An entry that names a file, such as `design/workflows/roles/story.md`, is refused as not a folder; no test names one of these files yet. Until S-0998 lands, `role: story`, `explore`, and `verify` are reserved, so the story role's own `files` cannot be tested here. If this runs first, S-0998 and S-1001 cover it with their readers.
