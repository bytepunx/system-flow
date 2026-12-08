---
id: T-3751
type: task
nature: remediation
title: flai check advises a host-wide checks list still held, and flai serve says so once at its start
status: backlog
parent: S-0886
owner: alex
created: 2026-12-08T03:16:35Z
updated: 2026-12-08T06:54:06Z
transitions: []
stream: S-0886
tags: [flai]
touches: [flai/internal/check/hostchecks.go, flai/internal/check/hostchecks_test.go, flai/internal/check/story.go, flai/internal/check/scope.go, flai/internal/verify/story.go, flai/cmd/serve.go, flai/cmd/serve_test.go]
after: [T-3750]
---
# T-3751 flai check advises a host-wide checks list still held, and flai serve says so once at its start

## Work

- Add a rule in a new `flai/internal/check/hostchecks.go`, run beside `AgentImage` in `flai/internal/check/story.go`: while the host configuration holds a host-wide checks list, `flai check` in a served project advises it, naming the list, the projects it reaches, and the move command. Read the host configuration with `config.Parse` from the file `FLAI_CONFIG` names, else `~/.flai/config.json`, never `config.Load` (D-0604). The finding is advisory, so `--strict` passes over it, as the ADR names.
- In `flai/cmd/serve.go`, log once at `flai serve`'s start, to its log and its journal, that a host-wide list is held, what it reaches, and the move command.
- Tests in `hostchecks_test.go` and `serve_test.go`: a held list gives the advice and the line; a host with none gives neither.

Waits for T-3750: it names the move command and the reach T-3750 builds.

## Done when

- `flai check` advises a held host-wide list and `flai serve` logs it once at its start; a host without one gets neither, and the tests prove both.
- `flai test` passes on the changed paths.

## Notes
