---
id: T-4435
type: task
nature: improvement
title: A host API method pushes a story's branch to the forge, behind the forge host action
status: backlog
parent: S-1042
owner: alex
created: 2026-12-23T04:00:33Z
updated: 2026-12-23T04:00:33Z
transitions: []
stream: S-1042
tags: [cli]
touches: [flai/internal/hostapi/forge_push.go, flai/internal/hostapi/forge_push_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/contract_test.go]
---
# T-4435 A host API method pushes a story's branch to the forge, behind the forge host action

## Work

Criterion 1. It waits for nothing in this story; the story waits for S-1031 and S-1032.

- Add the spec in a new `forge_push.go`, merged in `writeMethods` (`flai/internal/hostapi/writes_methods.go`). Its `build` runs `flai forge push S-nnnn` (`flai/cmd/forge.go`, `newForgePushCmd`). Refuse it for a project under local acceptance, as `forgeAcceptance` judges for `accept.run`.
- Add it to the contract test.

## Done when

- Tests in `forge_push_test.go` cover a push, local acceptance refused, and the host action off.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
