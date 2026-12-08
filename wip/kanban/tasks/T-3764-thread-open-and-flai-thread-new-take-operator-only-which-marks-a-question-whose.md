---
id: T-3764
type: task
nature: improvement
title: thread_open and flai thread new take operator_only, which marks a question whose answer only the operator can carry out
status: done
parent: S-0893
owner: alex
created: 2026-12-08T08:57:45Z
updated: 2026-12-08T11:25:55Z
transitions:
  - to: ready
    at: 2026-12-08T11:18:16Z
    by: agent-S-0893
  - to: in-progress
    at: 2026-12-08T11:18:16Z
    by: agent-S-0893
  - to: done
    at: 2026-12-08T11:25:55Z
    by: agent-S-0893
stream: S-0893
tags: [flai, orchestration]
touches: [flai/cmd/thread.go, flai/cmd/thread_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, design/system/flai-cli.md, flai/internal/mcpserver/folder.go, flai/internal/threads/threads.go]
after: [T-3762]
usage:
  source: log
  seconds: 455
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 52
      output: 398
      cache_read: 2092577
      cache_write: 72518
      cost: 0.8489
---
# T-3764 thread_open and flai thread new take operator_only, which marks a question whose answer only the operator can carry out

## Work

This task gives the opener's mark to the agents that open threads. It waits for T-3762, which adds `NewOptions.OperatorOnly` to `flai/internal/threads`.

- `flai/cmd/thread.go`: `flai thread new --operator-only` passes the mark to `threads.New`. Its help says that flai serve then never confirms a recommendation on the thread after `orchestration.permissions.confirm_after`, and names the ADR from T-3761.
- `flai/internal/mcpserver/server.go`: `ThreadOpenIn` gains `operator_only`, with a jsonschema description in the same words, and `threadOpen` passes it on.
- Tests in `flai/cmd/thread_test.go` and `flai/internal/mcpserver/server_test.go`: each surface writes the opener's paragraph, and leaves it out when the flag is not given.
- Docs: the thread commands in `docs/users/flai.md`, beside the `--operator-only` example of `flai thread reply`, and the `flai thread` row of `design/system/flai-cli.md`. Run `make flai-reference` so `docs/users/flai-reference.md` and the flag index in `docs/operators/settings.md` carry the new flag.

## Done when

- `flai thread new --operator-only` and `thread_open` with `operator_only` open a thread that flai serve's confirmer passes over, as T-3762's test shows for the library.
- `TestReferenceIsCurrent`, `TestFlagIndexIsCurrent`, and the new tests pass, and `flai test` passes on the changed paths.

## Notes
