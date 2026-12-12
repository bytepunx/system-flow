---
id: T-3997
type: task
nature: improvement
title: Set a harness's provider with flai serve agent harness and the host API, and remove flai serve agent provider and settings.provider
status: done
parent: S-0945
owner: alex
created: 2026-12-11T19:12:57Z
updated: 2026-12-12T03:47:45Z
transitions:
  - to: ready
    at: 2026-12-12T03:03:33Z
    by: agent-S-0945
  - to: in-progress
    at: 2026-12-12T03:03:33Z
    by: agent-S-0945
  - to: done
    at: 2026-12-12T03:47:45Z
    by: agent-S-0945
stream: S-0945
tags: [cli]
touches: [flai/cmd/serve_provider.go, flai/cmd/serve_forge.go, flai/cmd/serve_agent.go, flai/cmd/serve_harness.go, flai/cmd/serve_actions_test.go, flai/cmd/serve_settings.go, flai/cmd/serve_view.go, flai/cmd/agent.go, flai/cmd/agent_test.go, flai/cmd/edit.go, flai/cmd/items.go, flai/cmd/guard.go, flai/cmd/check.go, flai/cmd/check_stats_test.go, flai/internal/guard/guard.go, flai/internal/guard/hostconfig.go, flai/internal/guard/hostconfig_test.go, flai/internal/guard/guard_tables.go, flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_outcome.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/mcpserver/items_write.go, flai/internal/mcpserver/items_write_test.go, flai/internal/mcpserver/folder.go, flai/internal/config/config.go, flai/internal/config/config_test.go, flai/internal/manifest/provider.go, flai/internal/manifest/provider_test.go, flaiover/src/lib/server/agent.ts, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-3996]
usage:
  source: log
  seconds: 2652
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1722
      output: 126197
      cache_read: 28022430
      cache_write: 1089138
      cost: 13.9883
---
# T-3997 Set a harness's provider with flai serve agent harness and the host API, and remove flai serve agent provider and settings.provider

## Work

Implement ADR-0369 §1's commands and §4's removals:

- `flai serve agent harness` gains `--api`, `--base-url`, `--key-env`, `--spend-key-env`, and `--model alias=name` (repeated), on host-wide and project harnesses alike, and `--reset` clears them with the rest.
- Delete `flai/cmd/serve_provider.go` and its registration; `flai serve settings` and `serve_view.go` (`settings.get`) list each harness's provider fields with `key_set` and `spend_key_set`, never a value, and drop the host `providers`.
- `settings.harness` carries the same keys; `settings.provider` is removed from the host API.
- `--provider` on `flai agent set`, `flai story new`, and `flai edit` takes only an empty value, which removes the key, and refuses any other naming the harness setting; the host API's agent writes (`writes_items.go`, `writes_outcome.go`, `settings.go`) follow.
- `flai guard`'s host-configuration tables know the new harness flags and no longer list `flai serve agent provider`.
- Remove what in `config.go` and `manifest/provider.go` no longer has a caller (`WithProvider`, `WithoutProvider`, the old resolve), keeping only what reads a retired key to report it.
- Regenerate `docs/users/flai-reference.md` and the flag index in `docs/operators/settings.md` with `make flai-reference` (D-0711).

Waits for T-3996, whose serve callers it builds on.

## Done when

Tests cover the flags, the host API's provider fields, the empty-only `--provider`, and the removed command and method, and `flai test` passes on `flai/cmd`, `flai/internal/hostapi`, `flai/internal/guard`, and the docs it regenerated.

## Notes
