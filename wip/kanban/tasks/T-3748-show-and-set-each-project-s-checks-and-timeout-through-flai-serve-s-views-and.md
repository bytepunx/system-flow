---
id: T-3748
type: task
nature: improvement
title: Show and set each project's checks and timeout through flai serve's views and the host API's settings methods
status: backlog
parent: S-0885
owner: alex
created: 2026-12-08T03:16:14Z
updated: 2026-12-08T03:16:14Z
transitions: []
stream: S-0885
tags: [flai]
touches: [flai/cmd/serve_view.go, flai/cmd/serve_settings.go, flai/cmd/serve_settings_test.go, flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go, flai/internal/hostapi/writes_test.go]
after: [T-3746]
---
# T-3748 Show and set each project's checks and timeout through flai serve's views and the host API's settings methods

## Work

- In `flai/cmd/serve_view.go` and `flai/cmd/serve_settings.go`, give each project's checks and timeout, its manifest's `checks:`, and which applies, in place of one host list, so `settings.get` and `flai serve settings` answer per project.
- In `flai/internal/hostapi/settings.go`, make `settings.check` and `settings.checks_timeout` pass the request's project to `flai serve checks set|clear|timeout --project <root>`.
- Extend `serve_settings_test.go`, `settings_test.go`, and the mapping tests in `writes_test.go`: a write for one project changes nothing in another, and the view names each project's.

Waits for T-3746: it reads the per-project config and the `--project` flag T-3746 adds. It shares no path with T-3747 and runs beside it.

## Done when

- `settings.get` and `flai serve settings` give each project's checks and timeout, and the host API's settings writes change only the project they name.
- `flai test` passes on the changed paths, and flaiover's tests of the built flai pass (`flai test flaiover-flai`).

## Notes
