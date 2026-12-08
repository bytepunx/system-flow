---
id: T-3746
type: task
nature: improvement
title: Name a project's checks and timeout where the ADR says, and give flai serve checks the project it acts on
status: backlog
parent: S-0885
owner: alex
created: 2026-12-08T03:16:01Z
updated: 2026-12-08T03:16:01Z
transitions: []
stream: S-0885
tags: [flai]
touches: [flai/internal/config/config.go, flai/internal/config/config_test.go, flai/cmd/serve_checks.go, flai/cmd/serve_actions_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go]
---
# T-3746 Name a project's checks and timeout where the ADR says, and give flai serve checks the project it acts on

## Work

- Read S-0883's accepted ADR first.
- In `flai/internal/config/config.go`, add a project's checks and timeout where the ADR names them, keyed by the project's root as `host_actions` and `agent.projects` are. Keep the host-wide `checks.commands` and `checks.timeout_minutes` readable, with today's reach, so that no project loses or gains checks by this story alone: S-0886 moves them.
- If the ADR puts a timeout in the manifest, add it in `flai/internal/manifest/manifest.go` beside `checks:`, with a parse test in `manifest_test.go`.
- In `flai/cmd/serve_checks.go`, give `set`, `timeout`, `clear`, and `show` `--project <root>`, defaulting to the project in the working directory, as `flai serve agent set` does. Make `set` refuse a name the host API's `checkName` refuses (`flai/internal/hostapi/settings.go`), the same 32-character rule.
- Extend `TestChecksRoundTrip` in `config_test.go` and `TestServeChecksCommands` in `serve_actions_test.go`: two projects' checks and timeouts round-trip apart, and a change to one leaves the other as it was.

Waits for nothing in this story: it is the first layer.

## Done when

- The configuration holds each project's checks and timeout apart, the host-wide keys still parse, and `flai serve checks` acts on the project it names.
- `flai test` passes on the changed paths.

## Notes
