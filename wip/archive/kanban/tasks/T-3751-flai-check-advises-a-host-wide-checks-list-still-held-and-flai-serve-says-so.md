---
id: T-3751
type: task
nature: remediation
title: flai check advises a host-wide checks list still held, and flai serve says so once at its start
status: done
parent: S-0886
owner: alex
created: 2026-12-08T03:16:35Z
updated: 2026-12-08T07:41:29Z
transitions:
  - to: ready
    at: 2026-12-08T07:22:04Z
    by: agent-S-0886
  - to: in-progress
    at: 2026-12-08T07:22:04Z
    by: agent-S-0886
  - to: done
    at: 2026-12-08T07:41:29Z
    by: agent-S-0886
stream: S-0886
tags: [flai]
touches: [flai/internal/check/hostchecks.go, flai/internal/check/hostchecks_test.go, flai/internal/check/hostchecks_external_test.go, flai/internal/check/check.go, flai/internal/check/story.go, flai/internal/check/scope.go, flai/internal/verify/story.go, flai/cmd/serve.go, flai/cmd/serve_test.go, flai/internal/config/config.go, flai/internal/serve/checks_config.go, flai/internal/serve/checks_test.go, flai/internal/serve/kluster.go, flai/cmd/serve_actions_test.go, flai/cmd/serve_agent.go, flai/cmd/serve_checks.go]
after: [T-3750]
usage:
  source: log
  seconds: 1165
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 89
      output: 28978
      cache_read: 5923599
      cache_write: 281313
      cost: 3.4273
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
