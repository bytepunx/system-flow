---
id: T-4035
type: task
nature: feature
title: Add flai assistant list, show, send, and delete
status: done
parent: S-0953
owner: alex
created: 2026-12-11T19:16:05Z
updated: 2026-12-13T00:49:30Z
transitions:
  - to: ready
    at: 2026-12-13T00:34:17Z
    by: agent-S-0953
  - to: in-progress
    at: 2026-12-13T00:34:17Z
    by: agent-S-0953
  - to: done
    at: 2026-12-13T00:49:30Z
    by: agent-S-0953
stream: S-0953
tags: [cli]
touches: [flai/cmd/assistant.go, flai/cmd/assistant_test.go, flai/cmd/root.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-4031]
usage:
  source: log
  seconds: 913
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 380
      output: 41143
      cache_read: 7301398
      cache_write: 332259
      cost: 4.1264
---
# T-4035 Add flai assistant list, show, send, and delete

## Work

Write `flai/cmd/assistant.go`: `flai assistant list` (newest activity first, unread and running marked), `show <id>` (which marks it read), `send [--to <id>] <text>` (a new conversation without an id; it runs the turn in this process, as ADR-0373 § 4 says, and prints the reply), and `delete <id>` (refused while a turn runs), each with `--json`, each refusing while the assistant is disabled or its host action is off, naming which. Register the command, and regenerate `docs/users/flai-reference.md` and the flag index in `docs/operators/settings.md` (D-0711). Waits for T-4031, whose turn it runs.

## Done when

`assistant_test.go` covers each command and each refusal, and `flai test` passes on `flai/cmd` and the settings index.

## Notes
