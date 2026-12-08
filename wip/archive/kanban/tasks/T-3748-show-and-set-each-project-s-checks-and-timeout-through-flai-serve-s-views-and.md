---
id: T-3748
type: task
nature: improvement
title: Show and set each project's checks and timeout through flai serve's views and the host API's settings methods
status: done
parent: S-0885
owner: alex
created: 2026-12-08T03:16:14Z
updated: 2026-12-08T06:35:22Z
transitions:
  - to: ready
    at: 2026-12-08T06:01:40Z
    by: agent-S-0885
  - to: in-progress
    at: 2026-12-08T06:01:42Z
    by: agent-S-0885
  - to: done
    at: 2026-12-08T06:35:22Z
    by: agent-S-0885
stream: S-0885
tags: [flai]
touches: [flai/cmd/serve_view.go, flai/cmd/serve_settings.go, flai/cmd/serve_settings_test.go, flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go, flai/internal/hostapi/writes_test.go]
after: [T-3746]
usage:
  source: log
  seconds: 2020
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 123
      output: 39604
      cache_read: 7800872
      cache_write: 337245
      cost: 4.2822
---
# T-3748 Show and set each project's checks and timeout through flai serve's views and the host API's settings methods

## Work

T-3746 added `config.ChecksConfig.Projects`, the shared check-name rule in config, the one-project resolver in `flai/internal/serve/checks_config.go`, and `--project <root>` on `flai serve checks set|timeout|clear|show`, whose `show --json` answers the project's override, the host-wide list, the manifest's, and `applies`.

- `flai/cmd/serve_view.go` (`settings.get`'s view): `checks` becomes the project's own override as `settings.check` writes it, `{commands, timeout_minutes}` (timeout 0 when unset), so the dashboard's existing fields keep their shape; add `checks_applies` (source, commands, timeout_minutes, timeout_from, from the resolver), `checks_hostwide` (the host-wide list and timeout while the host holds one), and `manifest_checks_timeout_minutes` beside `manifest_checks`.
- `flai/cmd/serve_settings.go`: `flai serve settings` prints the project's checks, timeout, and which applies, from the same view.
- `flai/internal/hostapi/settings.go`: `settings.check` and `settings.checks_timeout` pass `--project=<the request's project root>` to `flai serve checks set|clear|timeout`; `checkName` uses config's rule, so the host API and `flai serve checks set` refuse the same names.
- Tests: `serve_settings_test.go`, `settings_test.go`, and the mapping tests in `writes_test.go`: a write for one project carries its root and changes nothing in another; the view names the project's own and which applies.

Waits for T-3746: it reads the config, the rule, and the flag T-3746 adds. It shares no path with T-3747 and runs beside it.

## Done when

- `settings.get` and `flai serve settings` give the project's checks and timeout, its manifest's, and which applies, and the host API's settings writes change only the project they name.
- `flai test` passes on the changed paths, flaiover's tests of the built flai included (`flaiover-flai`).

## Notes
