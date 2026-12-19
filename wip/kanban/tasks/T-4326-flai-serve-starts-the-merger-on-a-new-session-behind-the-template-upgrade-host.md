---
id: T-4326
type: task
nature: feature
title: flai serve starts the merger on a new session behind the template upgrade host action
status: backlog
parent: S-1018
owner: alex
created: 2026-12-19T19:43:12Z
updated: 2026-12-19T19:43:12Z
transitions: []
stream: S-1018
tags: [cli, agents]
touches: [flai/internal/serve/role.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/hostapi/writes_actions.go, flai/cmd/serve_actions.go, flai/cmd/serve_actions_test.go, docs/operators/settings.md]
after: [T-4323, T-4324]
---
# T-4326 flai serve starts the merger on a new session behind the template upgrade host action

## Work

Add the host action S-1015's ADR names to `writes_actions.go` and `flai/cmd/serve_actions.go`, with its row in `docs/operators/settings.md`. In `flai/internal/serve/merger.go`, start the merger when a session starts, behind that action, in the session's worktree, with the start prompt its role file renders over the session; add it to `builtinRoles` in `role.go`, so its run shows and its activity is logged as any strategic role's. Test that a session start starts one run, that the host action off starts none, and that a second start while one runs starts none. It waits for T-4324, whose role file it starts, and for T-4323, since `docs/operators/settings.md` is in both and T-4323's resolve command is what the started run calls.

## Done when

A session start starts the merger once behind its host action, under tests, and the settings index names the action.

## Notes
