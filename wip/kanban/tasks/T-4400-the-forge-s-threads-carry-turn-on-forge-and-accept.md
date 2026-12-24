---
id: T-4400
type: task
nature: improvement
title: The forge's threads carry Turn on forge and Accept
status: backlog
parent: S-1034
owner: alex
created: 2026-12-23T03:53:42Z
updated: 2026-12-23T03:53:42Z
transitions: []
stream: S-1034
tags: [cli]
touches: [flai/internal/serve/forge.go, flai/internal/serve/forge_test.go]
after: [T-4397]
---
# T-4400 The forge's threads carry Turn on forge and Accept

## Work

Criteria 3 and 5. It waits for T-4397, whose constructors it uses.

- `flai/internal/serve/forge.go` (about lines 223, 286, and 292): `settings.action` for `forge` where the text says `flai serve enable forge`, and `accept.run` where it says `flai accept`. `flai forge push` keeps its words; its own story adds the method and the button.

## Done when

- Tests in `forge_test.go` find the actions.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
