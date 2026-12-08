---
id: T-3750
type: task
nature: remediation
title: Move a host-wide checks list and timeout to the projects the operator names, and bound its reach until it is moved
status: done
parent: S-0886
owner: alex
created: 2026-12-08T03:16:28Z
updated: 2026-12-08T07:21:48Z
transitions:
  - to: ready
    at: 2026-12-08T06:54:14Z
    by: agent-S-0886
  - to: in-progress
    at: 2026-12-08T06:54:14Z
    by: agent-S-0886
  - to: done
    at: 2026-12-08T07:21:48Z
    by: agent-S-0886
stream: S-0886
tags: [flai]
touches: [flai/internal/config/config.go, flai/internal/config/config_test.go, flai/cmd/serve_checks.go, flai/cmd/serve_checks_test.go, flai/cmd/serve_actions_test.go, flai/internal/serve/checks_config.go, flai/internal/serve/checks_test.go, flai/internal/serve/checks.go, flai/internal/serve/kluster.go, flai/cmd/serve_agent.go, flai/cmd/serve_settings.go, flai/cmd/serve_settings_test.go, flai/cmd/import_commit.go, docs/users/flai-reference.md, docs/operators/settings.md]
usage:
  source: log
  seconds: 1654
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 94
      output: 403
      cache_read: 5401904
      cache_write: 301731
      cost: 2.2323
---
# T-3750 Move a host-wide checks list and timeout to the projects the operator names, and bound its reach until it is moved

## Work

- Read S-0883's accepted ADR on the upgrade first.
- In `flai/cmd/serve_checks.go`, add the move the ADR names, such as `flai serve checks move --project <root> [--project <root>...]`: it writes the host-wide `checks.commands` and `checks.timeout_minutes` into each named project's checks and timeout, as S-0885 keys them, and removes the host-wide keys once every project that needed them has them. It refuses, changing nothing, when a named project already has checks of its own, unless the ADR says otherwise.
- In `flai/internal/config/config.go`, keep the host-wide keys readable for as long as the ADR keeps them, after the `retiredPermissions` precedent (`manifest/manifest_roles.go`, S-0868).
- In `flai/internal/serve/checks_config.go`, bound the host-wide list's reach until it is moved to what the ADR names, and never to a project with checks of its own.
- Tests: the move in `serve_actions_test.go` and `config_test.go`; the bounded reach in `flai/internal/serve/checks_test.go`.

Waits for nothing in this story: it is the first layer.

## Done when

- One command moves a host-wide list and timeout to the named projects and removes the host-wide keys, and the tests prove it, the refusals included.
- Until moved, the host-wide list reaches only what the ADR names, and the test proves it.
- `flai test` passes on the changed paths.

## Notes
