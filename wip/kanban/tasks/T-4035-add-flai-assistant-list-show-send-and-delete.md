---
id: T-4035
type: task
nature: feature
title: Add flai assistant list, show, send, and delete
status: backlog
parent: S-0953
owner: alex
created: 2026-12-11T19:16:05Z
updated: 2026-12-11T19:16:05Z
transitions: []
stream: S-0953
tags: [cli]
touches: [flai/cmd/assistant.go, flai/cmd/assistant_test.go]
after: [T-4031]
---
# T-4035 Add flai assistant list, show, send, and delete

## Work

Write `flai/cmd/assistant.go`: `flai assistant list` (newest activity first, unread and running marked), `show <id>`, `send [<id>] <text>` (a new conversation without an id; it asks `flai serve` to run the turn and prints the reply, or answers at once with `--no-wait`), and `delete <id>`, each with `--json`, refusing while the assistant is disabled or its host action is off, naming which. Waits for T-4031, whose turn it asks for.

## Done when

`assistant_test.go` covers each command and each refusal, and `flai test` passes on `flai/cmd`.

## Notes
