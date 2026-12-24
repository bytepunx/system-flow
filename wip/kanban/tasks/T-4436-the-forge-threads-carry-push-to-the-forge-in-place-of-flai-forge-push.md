---
id: T-4436
type: task
nature: improvement
title: The forge threads carry Push to the forge in place of flai forge push
status: backlog
parent: S-1042
owner: alex
created: 2026-12-23T04:00:36Z
updated: 2026-12-23T06:44:08Z
transitions: []
stream: S-1042
tags: [cli]
touches: [flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go]
after: [T-4435]
---
# T-4436 The forge threads carry Push to the forge in place of flai forge push

## Work

Criterion 2. It waits for T-4435, whose method the action names.

- The forge failure thread (`failureText`, opened and replied to in `settle`, `flai/internal/serve/forge.go`) carries **Push to the forge** on `forge.push` for its story, with S-1031's action type in `flai/internal/actions`. Its words for the operator name no command.
- Line 223 (`skip`'s reason with the forge host action off) drops "or push one story with flai forge push", since a push behind `forge` would be refused there, and leaves S-1034's **Turn on forge**. Line 286 is the merged pull request's reason and is not a push. S-1034 changes the same texts: sync first.

## Done when

- Tests in `forge_test.go` find the action on the failure thread, and the off reason names no `flai forge push`.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Work revised by planner-S-1042 as TH-1588 agreed.
