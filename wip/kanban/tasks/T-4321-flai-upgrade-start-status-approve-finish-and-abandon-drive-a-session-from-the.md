---
id: T-4321
type: task
nature: feature
title: flai upgrade start, status, approve, finish, and abandon drive a session from the shell
status: backlog
parent: S-1017
owner: alex
created: 2026-12-19T19:42:45Z
updated: 2026-12-19T19:42:45Z
transitions: []
stream: S-1017
tags: [cli, template]
touches: [flai/cmd/upgrade_session.go, flai/cmd/upgrade_session_test.go, flai/cmd/upgrade.go, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-4319, T-4320]
---
# T-4321 flai upgrade start, status, approve, finish, and abandon drive a session from the shell

## Work

Add the subcommands `start`, `status`, `approve` (a path, or `--all`), `finish`, and `abandon` of `flai upgrade` in `flai/cmd/upgrade_session.go`, registered in `flai/cmd/upgrade.go` beside `diff`, each with `--json`, so that `flai upgrade` with no subcommand still runs as today. `start` takes `--ref`, `--template`, and `--var` as `flai upgrade` does. Regenerate the reference and the settings index's flag tables with `make flai-reference`. It waits for T-4319 and T-4320, whose status, approval, and finish it calls.

## Done when

Each subcommand runs a session end to end in a command test, and the reference and settings index are current.

## Notes
