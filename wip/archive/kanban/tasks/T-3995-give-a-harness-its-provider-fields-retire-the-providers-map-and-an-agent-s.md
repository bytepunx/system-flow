---
id: T-3995
type: task
nature: improvement
title: Give a harness its provider fields, retire the providers map and an agent's provider key, and report what still names one
status: done
parent: S-0945
owner: alex
created: 2026-12-11T19:12:47Z
updated: 2026-12-12T02:07:23Z
transitions:
  - to: ready
    at: 2026-12-12T01:37:59Z
    by: agent-S-0945
  - to: in-progress
    at: 2026-12-12T01:37:59Z
    by: agent-S-0945
  - to: done
    at: 2026-12-12T02:07:23Z
    by: agent-S-0945
stream: S-0945
tags: [cli]
touches: [flai/internal/config/config.go, flai/internal/config/config_test.go, flai/internal/manifest/provider.go, flai/internal/manifest/provider_test.go, flai/internal/manifest/agent.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/internal/check/check_layout.go, flai/internal/check/hostchecks.go, flai/internal/check/providers_test.go, docs/operators/settings.md, flai/internal/check/check_items.go, flai/internal/manifest/settings_test.go]
after: [T-3994]
usage:
  source: log
  seconds: 1764
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 590
      output: 43256
      cache_read: 9605048
      cache_write: 373316
      cost: 4.7947
---
# T-3995 Give a harness its provider fields, retire the providers map and an agent's provider key, and report what still names one

## Work

Implement ADR-0369 §1 and §4 in the configuration, the manifest, and the check:

- `HarnessHost` in `flai/internal/config/config.go` gains `api`, `base_url`, `key_env`, `spend_key_env`, and `models`, checked by `checkHarnesses` as `manifest.Provider.Problems` and `HostProviderProblems` check a provider today (api, base_url, key_env together or none), for every harness type, and a way to read a harness's provider (nil when it has no `base_url`; its name is the harness's name). `ForProject` keeps the project entry replacing the host-wide one whole.
- `AgentStart.Providers` stays parsed as a retired key (so `DisallowUnknownFields` still loads an old file) but `Parse` no longer refuses it; nothing but the reports reads it. The manifest's `providers` and an agent's `provider` stay parsed as retired the same way; `flai manifest set` refuses to write either.
- `flai/internal/manifest/provider.go` resolves a provider from a harness (replacing the host-map-plus-override `ResolveProvider` for new callers); keep the old functions only while callers in other packages still use them, since T-3996 and T-3997 remove those callers.
- `flai check` warns, naming the harness setting that replaces it (`flai serve agent harness <name> --api <api> --base-url <url> --key-env <variable>`, with the entry's values where known): a host configuration with `agent.providers` entries (through `check/hostchecks.go`), a manifest with `providers`, and an agent of the manifest or of an open story naming `provider`.
- Rows in `docs/operators/settings.md` for the new harness keys under `agent.harnesses.<name>` and `agent.projects.<name>.harnesses.<name>`, so `TestSettingsIndex` passes (D-0711); the prose stays for T-3999.

Waits for T-3994, whose decision it implements.

## Done when

Tests cover a harness's provider fields and their checks, an old configuration and manifest still loading and reported by `flai check`, and `flai test` passes on the changed packages and `docs/operators/settings.md`.

## Notes
