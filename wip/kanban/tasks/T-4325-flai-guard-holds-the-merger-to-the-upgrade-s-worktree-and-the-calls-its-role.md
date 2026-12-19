---
id: T-4325
type: task
nature: feature
title: flai guard holds the merger to the upgrade's worktree and the calls its role file allows
status: backlog
parent: S-1018
owner: alex
created: 2026-12-19T19:43:07Z
updated: 2026-12-19T19:43:07Z
transitions: []
stream: S-1018
tags: [cli, agents]
touches: [flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/cmd/guard.go]
after: [T-4324]
---
# T-4325 flai guard holds the merger to the upgrade's worktree and the calls its role file allows

## Work

In `flai/internal/guard/roles.go` and `flai/cmd/guard.go`, hold a session whose role is the merger to writes inside the open session's worktree and to the calls its role file allows, as the assistant's and the analyzer's rules hold theirs, and refuse it every other write, including the main checkout and the session's state file but through `flai upgrade resolve`. Test a write inside the worktree passing, a write in the main checkout refused, and a `flai upgrade finish` refused, since finishing is the operator's. It waits for T-4324, whose role name and calls it reads.

## Done when

The guard passes the merger's writes inside the worktree and its allowed calls, and refuses the rest, under tests.

## Notes
