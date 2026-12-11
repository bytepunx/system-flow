---
id: T-4037
type: task
nature: feature
title: Add the host methods assistant.list, get, send, read, and delete
status: backlog
parent: S-0954
owner: alex
created: 2026-12-11T19:16:20Z
updated: 2026-12-11T19:16:20Z
transitions: []
stream: S-0954
tags: [cli]
touches: [flai/internal/hostapi/assistant.go, flai/internal/hostapi/assistant_test.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/contract_test.go]
---
# T-4037 Add the host methods assistant.list, get, send, read, and delete

## Work

Write `flai/internal/hostapi/assistant.go` and register its methods: the reads `assistant.list` (id, title, last message's time and author, unread, running) and `assistant.get` (a conversation's messages from an offset), in `hostapi.go`; the writes `assistant.send`, `assistant.read`, and `assistant.delete`, in `writes_host.go`, under the `assistant` host action (`writes_actions.go`), the delete refused while a turn runs; each reading and writing S-0953's store and turn. Cover each in the contract test. First layer, beside T-4036, with no file in common.

## Done when

`assistant_test.go` and `contract_test.go` cover each method, the action off, and the refused delete, and `flai test` passes on `flai/internal/hostapi`.

## Notes
